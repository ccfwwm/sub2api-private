package admin

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type provisionedUser struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Status   string `json:"status"`
}

func decodeProvisioningBody(c *gin.Context, value any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		response.BadRequest(c, "Invalid provisioning fields")
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		response.BadRequest(c, "Invalid provisioning body")
		return false
	}
	return true
}

func (h *UserHandler) ProvisionUser(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email,max=254"`
		Password string `json:"password" binding:"required,min=8,max=72"`
		Name     string `json:"name" binding:"max=120"`
	}
	if !decodeProvisioningBody(c, &req) {
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Name = strings.TrimSpace(req.Name)
	if err := binding.Validator.ValidateStruct(req); err != nil || len(req.Password) > 72 {
		response.BadRequest(c, "Invalid email, name or password")
		return
	}
	key := c.GetHeader("Idempotency-Key")
	if len(key) < 16 || len(key) > 128 {
		response.BadRequest(c, "Valid Idempotency-Key required")
		return
	}
	if service.DefaultIdempotencyCoordinator() == nil {
		response.ErrorFrom(c, service.ErrIdempotencyStoreUnavail)
		return
	}
	// Fingerprint only the public fields. A replay returns the original account
	// and can never set or change its password.
	payload := struct{ Email, Name string }{req.Email, req.Name}
	actor := getAdminIDFromContext(c)
	executeAdminIdempotentJSONWithTimeout(c, "provision-user", payload, 7*24*time.Hour, 25*time.Second, func(ctx context.Context) (any, error) {
		user, err := h.adminService.CreateUser(ctx, &service.CreateUserInput{
			Email: req.Email, Password: req.Password, Username: req.Name,
			Role: service.RoleUser, ActorAdminID: actor,
		})
		if err != nil {
			return nil, err
		}
		return provisionedUser{ID: user.ID, Email: user.Email, Username: user.Username, Status: user.Status}, nil
	})
}

func (h *UserHandler) SetProvisionedUserStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		response.BadRequest(c, "Invalid user ID")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if !decodeProvisioningBody(c, &req) {
		return
	}
	if req.Status != service.StatusActive && req.Status != service.StatusDisabled {
		response.BadRequest(c, "Invalid user status")
		return
	}
	user, err := h.adminService.UpdateUser(c.Request.Context(), id, &service.UpdateUserInput{
		Status: req.Status, RequireRegularUser: true, ActorAdminID: getAdminIDFromContext(c),
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, provisionedUser{ID: user.ID, Email: user.Email, Username: user.Username, Status: user.Status})
}

// A dedicated scoped key is needed even when the caller also has an admin session.
func RequireUserProvisioningKey(c *gin.Context) {
	principal := adminaccess.FromContext(c.Request.Context())
	if principal == nil || principal.Policy.FullAccess {
		response.Forbidden(c, "A scoped provisioning key is required")
		c.Abort()
		return
	}
	c.Next()
}
