package admin

import (
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

func (h *AccountHandler) MediaTestResult(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	result, err := h.accountTestService.MediaTestResult(c.Request.Context(), id, c.Param("test_id"))
	if err != nil {
		response.NotFound(c, "Test not found")
		return
	}
	response.Success(c, result)
}
func (h *AccountHandler) MediaTestArtifact(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	path, mime, err := h.accountTestService.MediaTestArtifact(c.Request.Context(), id, c.Param("test_id"), c.Param("key"))
	if err != nil {
		response.NotFound(c, "Artifact not found")
		return
	}
	c.Header("Content-Type", mime)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.File(path)
}

func (h *AccountHandler) MediaTestList(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	var after, before *time.Time
	if raw := c.Query("started_after"); raw != "" {
		if parsed, parseErr := time.Parse(time.RFC3339, raw); parseErr == nil {
			after = &parsed
		}
	}
	if raw := c.Query("started_before"); raw != "" {
		if parsed, parseErr := time.Parse(time.RFC3339, raw); parseErr == nil {
			before = &parsed
		}
	}
	items, total, err := h.accountTestService.ListMediaTestResultsFiltered(c.Request.Context(), id, c.Query("model"), c.Query("status"), after, before, page, pageSize)
	if err != nil {
		response.Error(c, 503, err.Error())
		return
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	pages := (total + pageSize - 1) / pageSize
	if pages == 0 {
		pages = 1
	}
	if page > pages {
		page = pages
		items, _, err = h.accountTestService.ListMediaTestResultsFiltered(c.Request.Context(), id, c.Query("model"), c.Query("status"), after, before, page, pageSize)
		if err != nil {
			response.Error(c, 503, err.Error())
			return
		}
	}
	response.Success(c, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize, "pages": pages})
}

func (h *AccountHandler) MediaTestRecover(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	result, err := h.accountTestService.RecoverMediaTest(c.Request.Context(), id, c.Param("test_id"))
	if err != nil {
		response.Error(c, 409, err.Error())
		return
	}
	response.Success(c, result)
}
