package admin

import (
	"errors"
	"net/netip"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/loginprotection"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type loginIPAllowlistRequest struct {
	Network string `json:"network" binding:"required"`
	Label   string `json:"label"`
}

func (h *SettingHandler) SetLoginProtection(store *loginprotection.Store, firewallConfigured bool) {
	h.loginProtection, h.loginFirewallConfigured = store, firewallConfigured
}

func (h *SettingHandler) loginProtectionAccess(c *gin.Context, write bool) bool {
	if reason, machine := middleware.MachineCredentialReason(c); machine {
		response.ErrorFrom(c, infraerrors.Forbidden(reason, "An administrator browser session is required"))
		return false
	}
	if h.loginProtection == nil {
		response.ErrorFrom(c, infraerrors.ServiceUnavailable("LOGIN_PROTECTION_UNAVAILABLE", "Login protection is unavailable"))
		return false
	}
	return !write || middleware.EnforceStepUp(c, h.totpService, h.userService, h.settingService)
}

func (h *SettingHandler) GetLoginProtection(c *gin.Context) {
	if !h.loginProtectionAccess(c, false) {
		return
	}
	settings, err := h.loginProtection.Settings(c.Request.Context())
	if !response.ErrorFrom(c, err) {
		response.Success(c, settings)
	}
}

func (h *SettingHandler) UpdateLoginProtection(c *gin.Context) {
	if !h.loginProtectionAccess(c, true) {
		return
	}
	var settings loginprotection.Settings
	if err := c.ShouldBindJSON(&settings); err != nil {
		response.BadRequest(c, "Invalid login protection settings")
		return
	}
	if err := settings.Validate(); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if settings.AutoBanEnabled && !h.loginFirewallConfigured {
		response.BadRequest(c, "Protected firewall networks are invalid")
		return
	}
	err := h.loginProtection.SaveSettings(c.Request.Context(), settings)
	if errors.Is(err, loginprotection.ErrReservedEmailInUse) {
		err = infraerrors.Conflict("LOGIN_EMAIL_PREFIX_IN_USE", err.Error())
	}
	if !response.ErrorFrom(c, err) {
		middleware.SetAuditExtra(c, map[string]any{"enabled": settings.CooldownEnabled, "blocking_enabled": settings.AutoBanEnabled})
		response.Success(c, settings)
	}
}

func (h *SettingHandler) ListLoginIPBans(c *gin.Context) {
	if !h.loginProtectionAccess(c, false) {
		return
	}
	page, size := response.ParsePagination(c)
	items, summary, err := h.loginProtection.List(c.Request.Context(), page, size)
	if !response.ErrorFrom(c, err) {
		response.Success(c, gin.H{
			"items": items, "total": summary.Total, "page": page, "page_size": size,
			"pages": max(1, (summary.Total+size-1)/size), "summary": summary,
		})
	}
}

func (h *SettingHandler) UnbanLoginIP(c *gin.Context) {
	h.updateLoginIP(c, false)
}

func (h *SettingHandler) SyncLoginIP(c *gin.Context) {
	h.updateLoginIP(c, true)
}

func (h *SettingHandler) updateLoginIP(c *gin.Context, sync bool) {
	if !h.loginProtectionAccess(c, true) {
		return
	}
	addr, err := netip.ParseAddr(c.Param("ip"))
	if err != nil || addr.Zone() != "" {
		response.BadRequest(c, "Invalid IP address")
		return
	}
	addr = addr.Unmap()
	// Older consoles omit the revision. New consoles bind the action to the
	// row the administrator saw, even across a step-up prompt.
	var revision int64
	if raw, ok := c.GetQuery("revision"); ok {
		revision, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || revision <= 0 {
			response.BadRequest(c, "Invalid ban revision")
			return
		}
	}
	var changed bool
	if sync {
		changed, err = h.loginProtection.Resync(c.Request.Context(), addr, revision)
	} else {
		changed, err = h.loginProtection.Unban(c.Request.Context(), addr, revision)
	}
	if !response.ErrorFrom(c, err) {
		middleware.SetAuditExtra(c, map[string]any{"target_ip": addr.String(), "revision": revision, "queued": changed})
		response.Accepted(c, gin.H{"queued": changed})
	}
}

func (h *SettingHandler) RetryLoginIPBans(c *gin.Context) {
	if !h.loginProtectionAccess(c, true) {
		return
	}
	count, err := h.loginProtection.RetryOutstanding(c.Request.Context())
	if !response.ErrorFrom(c, err) {
		middleware.SetAuditExtra(c, map[string]any{"requested_count": count})
		response.Accepted(c, gin.H{"queued": count})
	}
}

func (h *SettingHandler) ListLoginIPAllowlist(c *gin.Context) {
	if !h.loginProtectionAccess(c, false) {
		return
	}
	items, err := h.loginProtection.ListAllowlist(c.Request.Context())
	if !response.ErrorFrom(c, err) {
		response.Success(c, gin.H{"items": items})
	}
}

func (h *SettingHandler) AddLoginIPAllowlist(c *gin.Context) {
	if !h.loginProtectionAccess(c, true) {
		return
	}
	var req loginIPAllowlistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid IP allowlist entry")
		return
	}
	if _, err := loginprotection.NormalizeNetwork(req.Network); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	item, err := h.loginProtection.AddAllowlist(c.Request.Context(), req.Network, req.Label)
	var pgErr *pq.Error
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		response.ErrorFrom(c, infraerrors.Conflict("LOGIN_IP_ALLOWLIST_DUPLICATE", "The IP or network is already allowlisted"))
		return
	}
	if !response.ErrorFrom(c, err) {
		middleware.SetAuditExtra(c, map[string]any{"network": item.Network, "label": item.Label})
		response.Created(c, item)
	}
}

func (h *SettingHandler) DeleteLoginIPAllowlist(c *gin.Context) {
	if !h.loginProtectionAccess(c, true) {
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid IP allowlist ID")
		return
	}
	if err := h.loginProtection.DeleteAllowlist(c.Request.Context(), id); !response.ErrorFrom(c, err) {
		middleware.SetAuditExtra(c, map[string]any{"allowlist_id": id})
		response.Success(c, gin.H{"deleted": true})
	}
}
