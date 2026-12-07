//go:build unit

package admin

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type provisionUserService struct {
	service.AdminService
	creates int
	updates int
}

func (s *provisionUserService) CreateUser(_ context.Context, in *service.CreateUserInput) (*service.User, error) {
	s.creates++
	if in.Role != service.RoleUser || in.Balance != nil || len(in.AllowedGroups) != 0 {
		panic("unexpected provisioning defaults")
	}
	return &service.User{ID: 11, Email: in.Email, Username: in.Username, Status: service.StatusActive, Balance: 999}, nil
}
func (s *provisionUserService) UpdateUser(_ context.Context, id int64, in *service.UpdateUserInput) (*service.User, error) {
	s.updates++
	if !in.RequireRegularUser || in.Role != "" {
		panic("unsafe status update")
	}
	return &service.User{ID: id, Email: "user@example.com", Status: in.Status, Balance: 999}, nil
}

func TestUserProvisioningRejectsExtraFieldsAndReplaysOnlyPublicData(t *testing.T) {
	old := service.DefaultIdempotencyCoordinator()
	service.SetDefaultIdempotencyCoordinator(service.NewIdempotencyCoordinator(newMemoryIdempotencyRepoStub(), service.DefaultIdempotencyConfig()))
	t.Cleanup(func() { service.SetDefaultIdempotencyCoordinator(old) })

	svc := &provisionUserService{}
	h := &UserHandler{adminService: svc}
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if c.GetHeader("X-Test-Scope") != "" {
			c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{KeyID: "provisioning", Policy: adminaccess.Policy{GlobalPermissions: []string{"users.create", "users.status"}}}))
		}
	})
	r.POST("/users/provision", RequireUserProvisioningKey, h.ProvisionUser)
	r.PATCH("/users/:id/provisioned-status", RequireUserProvisioningKey, h.SetProvisionedUserStatus)
	send := func(method, path, body string, scoped bool) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Idempotency-Key", "test-provision-idempotency-key")
		if scoped {
			req.Header.Set("X-Test-Scope", "yes")
		}
		r.ServeHTTP(w, req)
		return w
	}
	const create = "/users/provision"
	const status = "/users/11/provisioned-status"
	valid := `{"email":" User@Example.com ","password":"test-password","name":" User "}`
	require.Equal(t, 403, send("POST", create, valid, false).Code)
	require.Equal(t, 400, send("POST", create, `{"email":"user@example.com","password":"test-password","role":"admin"}`, true).Code)
	require.Equal(t, 400, send("PATCH", status, `{"status":"disabled","balance":10}`, true).Code)
	for range 2 {
		resp := send("POST", create, valid, true)
		require.Equal(t, 200, resp.Code, resp.Body.String())
		require.Contains(t, resp.Body.String(), `"email":"user@example.com"`)
		require.NotContains(t, resp.Body.String(), "balance")
		require.NotContains(t, resp.Body.String(), "test-password")
	}
	require.Equal(t, 1, svc.creates)
	resp := send("PATCH", status, `{"status":"disabled"}`, true)
	require.Equal(t, 200, resp.Code, resp.Body.String())
	require.Contains(t, resp.Body.String(), `"status":"disabled"`)
	require.NotContains(t, resp.Body.String(), "balance")
	require.Equal(t, 1, svc.updates)
}
