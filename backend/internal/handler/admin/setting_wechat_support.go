package admin

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *SettingHandler) GetWeChatSupport(c *gin.Context) {
	cfg, err := h.settingService.GetWeChatSupport(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	response.Success(c, cfg)
}

func (h *SettingHandler) UpdateWeChatSupport(c *gin.Context) {
	var cfg service.WeChatSupport
	if err := c.ShouldBindJSON(&cfg); err != nil {
		response.BadRequest(c, "Invalid WeChat support settings")
		return
	}
	if err := h.settingService.SaveWeChatSupport(c.Request.Context(), cfg); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"enabled": cfg.Enabled})
}
