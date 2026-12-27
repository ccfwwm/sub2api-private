package handler

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/media"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestArtifactTicketScopeExpiryAndRevocation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, task, key string
		expiry          int64
		valid           bool
		storage         bool
	}{
		{"valid", "task-a", "video", time.Now().Add(time.Minute).Unix(), true, false},
		{"expired", "task-a", "video", time.Now().Add(-time.Minute).Unix(), false, false},
		{"other task", "task-b", "video", time.Now().Add(time.Minute).Unix(), false, false},
		{"other artifact", "task-a", "image", time.Now().Add(time.Minute).Unix(), false, false},
		{"storage substitution", "task-a", "video", time.Now().Add(time.Minute).Unix(), false, true},
		{"revoked administrator", "task-a", "video", time.Now().Add(time.Minute).Unix(), false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			blobs, err := media.NewBlobStore(t.TempDir(), strings.Repeat("s", 32))
			require.NoError(t, err)
			h := &MediaHandler{Engine: &media.Engine{Store: &media.Store{DB: db}, Blobs: blobs}}
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("GET", "/", nil)
			credentialQuery := `SELECT email,password_hash FROM users`
			mock.ExpectQuery(credentialQuery).WithArgs(int64(1)).WillReturnRows(sqlmock.NewRows([]string{"email", "password_hash"}).AddRow("admin@example.invalid", "hash"))
			credential, err := h.adminCredential(c, 1)
			require.NoError(t, err)
			ticket := adminArtifactTicket{Admin: 1, Task: tc.task, Key: tc.key, Expires: tc.expiry, Credential: credential}
			raw, _ := json.Marshal(ticket)
			var sealed []byte
			if tc.storage {
				sealed, err = blobs.Seal(raw)
			} else {
				sealed, err = blobs.SealAccess(raw)
			}
			require.NoError(t, err)
			if tc.valid {
				mock.ExpectQuery(credentialQuery).WithArgs(int64(1)).WillReturnRows(sqlmock.NewRows([]string{"email", "password_hash"}).AddRow("admin@example.invalid", "hash"))
			}
			if tc.name == "revoked administrator" {
				mock.ExpectQuery(credentialQuery).WithArgs(int64(1)).WillReturnRows(sqlmock.NewRows([]string{"email", "password_hash"}))
			}
			router := gin.New()
			router.GET("/tasks/:id/artifacts/:key", h.ArtifactAccessAuth, func(c *gin.Context) { require.True(t, requireMediaAdmin(c)); c.Status(204) })
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest("GET", "/tasks/task-a/artifacts/video?access="+base64.RawURLEncoding.EncodeToString(sealed), nil))
			expected := 403
			if tc.valid {
				expected = 204
			}
			require.Equal(t, expected, w.Code)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestArtifactTrackingOnlyOnFirstSuccessfulBodyWrite(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		calls  int
	}{
		{200, "file", 1}, {206, "part", 1}, {200, "", 0}, {304, "", 0}, {416, "error", 0},
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Writer.WriteHeader(tc.status)
		calls := 0
		writer := &artifactTrackingWriter{ResponseWriter: c.Writer, onFirstWrite: func() bool {
			calls++
			return false
		}}
		if tc.status == http.StatusNotModified {
			writer.WriteHeaderNow()
			n, err := writer.Write([]byte("not sent"))
			require.ErrorIs(t, err, http.ErrBodyNotAllowed)
			require.Zero(t, n)
		} else {
			_, err := writer.Write([]byte(tc.body))
			require.NoError(t, err)
			_, err = writer.WriteString(tc.body)
			require.NoError(t, err)
		}
		require.Equal(t, tc.calls, calls)
	}
}

func TestArtifactRangeHeadAndGone(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, method := range []string{"GET", "HEAD"} {
		t.Run(method, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { _ = db.Close() }()
			path := filepath.Join(t.TempDir(), "movie.mp4")
			require.NoError(t, os.WriteFile(path, []byte("0123456789"), 0600))
			mock.ExpectQuery(`SELECT file_path,mime_type,content_hash,`).WithArgs("task-a", "video").WillReturnRows(sqlmock.NewRows([]string{"file_path", "mime_type", "content_hash", "available"}).AddRow(path, "video/mp4", "fixture-hash", true))
			h := &MediaHandler{Engine: &media.Engine{Store: &media.Store{DB: db}}}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Params = gin.Params{{Key: "key", Value: "video"}}
			c.Request = httptest.NewRequest(method, "/content", nil)
			if method == "GET" {
				c.Request.Header.Set("Range", "bytes=2-5")
				mock.ExpectExec(`UPDATE media_artifacts`).WithArgs("task-a", "video").
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(`UPDATE media_artifacts`).WithArgs("task-a", "video").
					WillReturnResult(sqlmock.NewResult(0, 1))
			}
			h.serveArtifact(c, media.StoredTask{ID: "task-a", State: "completed"})
			if method == "GET" {
				require.Equal(t, http.StatusPartialContent, w.Code)
				require.Equal(t, "2345", w.Body.String())
				require.Equal(t, "bytes 2-5/10", w.Header().Get("Content-Range"))
			} else {
				require.Equal(t, 200, w.Code)
				require.Empty(t, w.Body.String())
			}
			require.Equal(t, "video/mp4", w.Header().Get("Content-Type"))
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestMediaReviewSummaryDropsSecretsAndInternalLocations(t *testing.T) {
	raw := map[string]any{"model": "test", "api_key": "secret", "password": "secret", "images": []any{"data:image/png;base64,AAAA", "/app/private/file.png", "https://user:secret@example.com/a.png?token=secret"}, "usage": map[string]any{"input_tokens": 12, "credential": "secret"}}
	clean := media.SafeReviewValue(raw, nil, 0)
	encoded, err := json.Marshal(clean)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "secret")
	require.NotContains(t, string(encoded), "/app/private")
	require.NotContains(t, string(encoded), "base64,AAAA")
	require.Contains(t, string(encoded), "input_tokens")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	(&MediaHandler{}).AdminTaskExport(c)
	require.Equal(t, 403, w.Code)
}

func TestMediaAdminReviewKeepsMediaButHidesCredentialsAndLocalPaths(t *testing.T) {
	raw := map[string]any{
		"images":   []any{"data:image/png;base64,AAAA", "/app/private/reference.png", "https://media.example.org/ref.png?signature=signed-reference"},
		"api_key":  "provider-secret",
		"response": "Bearer provider-secret",
		"usage":    map[string]any{"input_tokens": 12, "output_tokens": 8},
	}
	clean := mediaReviewValue(raw, 0)
	encoded, err := json.Marshal(clean)
	require.NoError(t, err)
	body := string(encoded)
	require.Contains(t, body, "data:image/png;base64,AAAA")
	require.NotContains(t, body, "/app/private")
	require.NotContains(t, body, "provider-secret")
	require.Contains(t, body, "signature=signed-reference")
	require.Contains(t, body, `"input_tokens":12`)
}

func TestMediaDirectFileIsolationAndRetention(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	blobs, err := media.NewBlobStore(t.TempDir(), strings.Repeat("k", 32))
	require.NoError(t, err)
	handler := &MediaHandler{Engine: &media.Engine{Store: &media.Store{DB: db}, Blobs: blobs}}
	router := gin.New()
	router.GET("/media/files/:filename", handler.DirectFile)
	router.HEAD("/media/files/:filename", handler.DirectFile)
	expires := time.Now().Add(time.Hour)
	task := media.Task{ID: "mt_abc", Status: "completed", Artifacts: []media.Artifact{{Key: "result", MIME: "image/png", Available: true, ExpiresAt: &expires}, {Key: "no-date", MIME: "image/png", Available: true}}}
	mock.ExpectQuery("SELECT value FROM settings").WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("https://media.example.org/v1"))
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest("GET", "https://untrusted.invalid/", nil)
	handler.directLinks(ctx, &task)
	link := task.Artifacts[0].URL
	require.True(t, strings.HasPrefix(link, "https://media.example.org/media/files/"))
	require.Contains(t, link, ".png?access=")
	require.Empty(t, task.Artifacts[1].URL)
	path := filepath.Join(t.TempDir(), "output")
	require.NoError(t, os.WriteFile(path, []byte("abcdef"), 0600))
	for _, test := range []struct {
		method, link string
		status       int
	}{
		{"GET", strings.Replace(link, ".png", ".mp4", 1), 404}, {"GET", link + "invalid", 404}, {"HEAD", link, 200}, {"GET", link, 206}, {"GET", link, 410},
	} {
		if test.status != 404 {
			mock.ExpectQuery("SELECT file_path.*delivered_at IS NOT NULL.*").WithArgs("mt_abc", "result", "image/png").WillReturnRows(sqlmock.NewRows([]string{"path", "mime", "hash", "available"}).AddRow(path, "image/png", "hash", test.status != 410))
			if test.status == 206 {
				mock.ExpectExec(`UPDATE media_artifacts`).WithArgs("mt_abc", "result").
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(`UPDATE media_artifacts`).WithArgs("mt_abc", "result").
					WillReturnResult(sqlmock.NewResult(0, 1))
			}
		}
		req := httptest.NewRequest(test.method, test.link, nil)
		if test.status == 206 {
			req.Header.Set("Range", "bytes=1-2")
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		require.Equal(t, test.status, recorder.Code)
		if test.status == 206 {
			require.Equal(t, "bc", recorder.Body.String())
		}
	}
	require.NoError(t, mock.ExpectationsWereMet())
}
