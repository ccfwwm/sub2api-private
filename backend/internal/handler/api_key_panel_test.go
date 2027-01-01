//go:build unit

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type panelKeyRepo struct {
	service.APIKeyRepository
	userID int64
}

func (r *panelKeyRepo) ListKeyOptions(_ context.Context, userID, _ int64, _ string, _ int) ([]service.APIKeyOption, error) {
	r.userID = userID
	return []service.APIKeyOption{{ID: 42, Name: "Work"}}, nil
}

func (r *panelKeyRepo) HasBatchImageKey(_ context.Context, userID int64) (bool, error) {
	r.userID = userID
	return true, nil
}

func TestAPIKeyPanelHandlers(t *testing.T) {
	repo := &panelKeyRepo{}
	h := NewAPIKeyHandler(service.NewAPIKeyService(repo, nil, nil, nil, nil, nil, nil))
	for _, tc := range []struct {
		handle gin.HandlerFunc
		want   string
	}{
		{h.ListOptions, `{"items":[{"id":42,"name":"Work"}],"next_before_id":0}`},
		{h.BatchImageAccess, `{"allowed":true}`},
	} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/?user_id=123", nil)
		tc.handle(c)
		require.Equal(t, http.StatusUnauthorized, w.Code)

		repo.userID = 0
		w = httptest.NewRecorder()
		c, _ = gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/?user_id=123", nil)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
		tc.handle(c)
		require.Equal(t, int64(7), repo.userID)
		require.Equal(t, http.StatusOK, w.Code)
		require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
		require.JSONEq(t, `{"code":0,"message":"success","data":`+tc.want+`}`, w.Body.String())
	}
}

func TestAPIKeyPanelInvalidFilters(t *testing.T) {
	repo := &panelKeyRepo{}
	h := NewAPIKeyHandler(service.NewAPIKeyService(repo, nil, nil, nil, nil, nil, nil))
	for _, query := range []string{"before_id=-1", "before_id=abc", "search=" + strings.Repeat("x", 101)} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/?"+query, nil)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
		h.ListOptions(c)
		require.Equal(t, http.StatusBadRequest, w.Code)
		require.Zero(t, repo.userID)
	}
}
