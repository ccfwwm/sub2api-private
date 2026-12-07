package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/loginprotection"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

const maxProtectedLoginBody = 64 << 10

func (h *AuthHandler) SetLoginProtection(store *loginprotection.Store, cooldown *loginprotection.Cooldown, addresses *loginprotection.AddressPolicy) {
	h.loginProtection, h.loginCooldown, h.loginBanAddresses = store, cooldown, addresses
}

// CheckLoginBan identifies the reserved input before validating the ordinary
// login form. The per-source limiter covers every request to the route.
func (h *AuthHandler) CheckLoginBan(c *gin.Context) {
	if h == nil || h.loginProtection == nil {
		return
	}
	settings, err := h.loginProtection.Settings(c.Request.Context())
	if err != nil {
		loginProtectionUnavailable(c, err)
		return
	}
	if !settings.AutoBanEnabled {
		return
	}
	if c.Request.Body == nil {
		c.Abort()
		response.BadRequest(c, "Invalid login request")
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxProtectedLoginBody))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			c.Abort()
			response.Error(c, http.StatusRequestEntityTooLarge, "Login request is too large")
			return
		}
		c.Abort()
		response.BadRequest(c, "Invalid login request")
		return
	}
	reserved, err := reservedLoginJSON(raw)
	if err != nil {
		c.Abort()
		response.BadRequest(c, "Invalid login request")
		return
	}
	if !reserved {
		c.Request.Body = io.NopCloser(bytes.NewReader(raw))
		return
	}

	addr, err := netip.ParseAddr(ip.GetTrustedClientIP(c))
	if err == nil && h.loginBanAddresses.AllowsBan(addr) {
		ctx, cancel := loginProtectionWriteContext(c)
		changed, err := h.loginProtection.BanReservedLogin(ctx, addr.Unmap())
		cancel()
		if err != nil {
			loginProtectionUnavailable(c, err)
			return
		}
		if changed {
			middleware.SetAuditExtra(c, map[string]any{"result": "login_ip_ban_enqueued", "target_ip": addr.Unmap().String()})
		}
	}
	c.Abort()
	response.Forbidden(c, "Login request denied")
}

func reservedLoginJSON(raw []byte) (bool, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return false, errors.New("expected login object")
	}
	var seenEmail, reserved bool
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return false, err
		}
		var rawValue json.RawMessage
		if err := decoder.Decode(&rawValue); err != nil {
			return false, err
		}
		field, ok := key.(string)
		if !ok {
			return false, errors.New("invalid login field")
		}
		if !strings.EqualFold(field, "email") {
			continue
		}
		if seenEmail {
			return false, errors.New("duplicate email field")
		}
		seenEmail = true
		var email string
		if err := json.Unmarshal(rawValue, &email); err != nil {
			return false, err
		}
		reserved = loginprotection.ReservedEmail(email)
	}
	if _, err := decoder.Token(); err != nil {
		return false, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return false, errors.New("unexpected content after login object")
	}
	return reserved, nil
}

func loginProtectionWriteContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(c.Request.Context()), 3*time.Second)
}

func loginProtectionUnavailable(c *gin.Context, err error) {
	slog.Error("login protection state unavailable", "error", err)
	c.Abort()
	response.ErrorWithDetails(c, http.StatusServiceUnavailable, "Login protection is temporarily unavailable", "LOGIN_PROTECTION_UNAVAILABLE", nil)
}

func respondLoginCooldown(c *gin.Context, wait time.Duration) {
	seconds := (wait + time.Second - 1) / time.Second
	c.Header("Retry-After", strconv.FormatInt(int64(seconds), 10))
	middleware.SetAuditExtra(c, map[string]any{"error_code": "LOGIN_COOLDOWN", "retry_after_seconds": int64(seconds)})
	response.ErrorWithDetails(c, http.StatusTooManyRequests, "Too many login attempts. Try again later.", "LOGIN_COOLDOWN", nil)
}
