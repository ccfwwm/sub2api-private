package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestImageStudioLoadsHostConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	t.Setenv("IMAGE_STUDIO_ORIGIN", "")
	t.Setenv("IMAGE_STUDIO_SECRET", "")
	path := filepath.Join(dir, ".image-studio.json")
	secret := strings.Repeat("s", 32)
	payload, err := json.Marshal(map[string]string{"origin": "https://image.example.test/", "secret": secret})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, payload, 0o600))
	require.Equal(t, ImageStudioConfig{Origin: "https://image.example.test", secret: secret}, LoadImageStudioConfig())
	t.Setenv("IMAGE_STUDIO_ORIGIN", "https://partial.example.test")
	require.Empty(t, LoadImageStudioConfig().Origin)
}

func TestImageStudioHandoffAndExchange(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	router := gin.New()
	secret := strings.Repeat("K", 32)
	origin := "https://image.example.test"
	jwt := func(c *gin.Context) {
		if c.GetHeader("Authorization") != "Bearer browser-token" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Set(string(servermiddleware.ContextKeyUser), servermiddleware.AuthSubject{UserID: 42})
		c.Set(string(servermiddleware.ContextKeyUserRole), "user")
		c.Set(servermiddleware.ContextKeyAuthEmail, "member@example.test")
		c.Next()
	}
	RegisterImageStudioRoutes(router.Group("/api/v1"), ImageStudioConfig{Origin: origin, secret: secret}, jwt, nil, client)

	post := func(path, bearer, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/image-studio"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+bearer)
		router.ServeHTTP(w, req)
		return w
	}
	require.Equal(t, http.StatusUnauthorized, post("/handoff", secret, "{}").Code)
	newHandoff := func() string {
		w := post("/handoff", "browser-token", "{}")
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
		var response struct {
			Data struct {
				Code     string `json:"code"`
				Callback string `json:"callback_url"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		require.Equal(t, origin+"/api/auth/sub2api/callback", response.Data.Callback)
		require.True(t, validImageStudioCode(response.Data.Code))
		return `{"code":"` + response.Data.Code + `"}`
	}
	body := newHandoff()
	require.Equal(t, http.StatusUnauthorized, post("/exchange", "browser-token", body).Code)
	w := post("/exchange", secret, body)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"user_id":"42"`)
	require.Contains(t, w.Body.String(), `"email":"member@example.test"`)
	require.Equal(t, http.StatusGone, post("/exchange", secret, body).Code)

	body = newHandoff()
	server.FastForward(imageStudioCodeTTL)
	require.Equal(t, http.StatusGone, post("/exchange", secret, body).Code)
}
