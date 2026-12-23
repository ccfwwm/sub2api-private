package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestCreativeStudioGrant(t *testing.T) {
	store := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: store.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	router := gin.New()
	secret := strings.Repeat("S", 32)
	pptSecret := strings.Repeat("P", 32)
	compaiSecret := strings.Repeat("C", 32)
	state := strings.Repeat("A", 43)
	expires := time.Now().Add(time.Hour)
	revoked := false
	jwt := func(c *gin.Context) {
		if c.GetHeader("Authorization") != "Bearer browser-token" || revoked {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Set(string(servermiddleware.ContextKeyUser), servermiddleware.AuthSubject{UserID: 42})
		c.Set(servermiddleware.ContextKeyAuthEmail, "creator@example.test")
		c.Set(servermiddleware.ContextKeyAuthExpiry, expires)
		c.Next()
	}
	RegisterCreativeStudioRoutes(router.Group("/api/v1"), CreativeStudioConfig{
		Origins:         map[string]string{"canvas": "https://canvas.example.test", "presenton": "https://ppt.example.test", "compainexus": "https://compai.example.test"},
		Callbacks:       map[string]string{"canvas": "/api/studio/callback", "presenton": "/api/v1/auth/sub2api/callback", "compainexus": "/api/compai/auth/sub2api/callback"},
		presentonSecret: pptSecret, compainexusSecret: compaiSecret,
		Origin: "https://canvas.example.test", secret: secret, keySecret: strings.Repeat("K", 32),
	}, &config.Config{}, &handler.Handlers{APIKey: &handler.APIKeyHandler{}, ModelPlaza: &handler.ModelPlazaHandler{}}, jwt, nil, nil, client)

	request := func(method, path, bearer, grant, user, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/api/v1/creative-studio"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+bearer)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Creative-Studio-Grant", grant)
		req.Header.Set("X-Creative-Studio-User", user)
		switch bearer {
		case pptSecret:
			req.Header.Set("X-Creative-Studio-Application", "presenton")
		case compaiSecret:
			req.Header.Set("X-Creative-Studio-Application", "compainexus")
		}
		router.ServeHTTP(w, req)
		return w
	}
	data := func(w *httptest.ResponseRecorder) map[string]string {
		t.Helper()
		var body struct {
			Data map[string]string `json:"data"`
		}
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body.Data
	}
	newCode := func() string {
		result := data(request(http.MethodPost, "/handoff", "browser-token", "", "", `{"state":"`+state+`"}`))
		require.Equal(t, "https://canvas.example.test/api/studio/callback", result["callback_url"])
		return result["code"]
	}
	require.Equal(t, http.StatusBadRequest, request(http.MethodPost, "/handoff", "browser-token", "", "", `{"state":"`+state+`","application":"unknown"}`).Code)
	require.Equal(t, http.StatusBadRequest, request(http.MethodPost, "/handoff", "browser-token", "", "", `{"state":"`+state+`","callback_path":"/redirect"}`).Code)
	require.Equal(t, http.StatusBadRequest, request(http.MethodPost, "/handoff", "browser-token", "", "", `{"state":"`+state+`","target_origin":"https://wrong.example.test"}`).Code)
	payload := func(code, state string) string {
		return `{"code":"` + code + `","state":"` + state + `"}`
	}
	exchange := func(code, state, bearer string) *httptest.ResponseRecorder {
		return request(http.MethodPost, "/exchange", bearer, "", "", payload(code, state))
	}
	pptCode := func() string {
		body, err := json.Marshal(map[string]string{"state": state, "application": "presenton"})
		require.NoError(t, err)
		result := data(request(http.MethodPost, "/handoff", "browser-token", "", "", string(body)))
		require.Equal(t, "https://ppt.example.test/api/v1/auth/sub2api/callback", result["callback_url"])
		return result["code"]
	}
	compaiCode := func() string {
		body, err := json.Marshal(map[string]string{"state": state, "application": "compainexus"})
		require.NoError(t, err)
		result := data(request(http.MethodPost, "/handoff", "browser-token", "", "", string(body)))
		require.Equal(t, "https://compai.example.test/api/compai/auth/sub2api/callback", result["callback_url"])
		return result["code"]
	}
	require.Equal(t, http.StatusUnauthorized, exchange(pptCode(), state, secret).Code)
	require.Equal(t, http.StatusUnauthorized, exchange(newCode(), state, pptSecret).Code)
	pptGrant := data(exchange(pptCode(), state, pptSecret))["grant"]
	compaiGrant := data(exchange(compaiCode(), state, compaiSecret))["grant"]
	require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, "/session", secret, pptGrant, "", "").Code)
	require.Equal(t, "42", data(request(http.MethodGet, "/session", pptSecret, pptGrant, "", ""))["user_id"])
	require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, "/session", secret, compaiGrant, "", "").Code)
	require.Equal(t, "42", data(request(http.MethodGet, "/session", compaiSecret, compaiGrant, "", ""))["user_id"])
	code := newCode()
	require.Equal(t, http.StatusUnauthorized, exchange(code, state, "browser-token").Code)
	grant := data(exchange(code, state, secret))["grant"]
	require.Equal(t, http.StatusGone, exchange(code, state, secret).Code)
	require.Equal(t, http.StatusUnauthorized, exchange(newCode(), strings.Repeat("B", 42)+"A", secret).Code)
	require.Equal(t, http.StatusConflict, request(http.MethodGet, "/session", secret, grant, "43", "").Code)
	require.Equal(t, http.StatusConflict, request(http.MethodPost, "/logout", secret, grant, "43", "").Code)
	require.Equal(t, "42", data(request(http.MethodGet, "/session", secret, grant, "42", ""))["user_id"])
	revoked = true
	require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, "/session", secret, grant, "42", "").Code)
	revoked = false
	require.Equal(t, http.StatusNoContent, request(http.MethodPost, "/logout", secret, grant, "", "").Code)
	require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, "/session", secret, grant, "", "").Code)
	code = newCode()
	store.FastForward(time.Hour + imageStudioCodeTTL)
	require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, "/session", compaiSecret, compaiGrant, "42", "").Code)
	require.Equal(t, http.StatusGone, exchange(code, state, secret).Code)
}
