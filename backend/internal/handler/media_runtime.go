package handler

import (
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/media"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

func (h *MediaHandler) AdminRuntime(c *gin.Context) {
	if !requireMediaAdmin(c) {
		return
	}
	c.Header("Cache-Control", "no-store")
	if c.Request.Method == http.MethodPut {
		var input media.RuntimeRecord
		if c.ShouldBindJSON(&input) != nil {
			response.BadRequest(c, "Invalid runtime settings")
			return
		}
		subject, _ := middleware.GetAuthSubjectFromContext(c)
		if err := h.Engine.SaveRuntime(c.Request.Context(), input, subject.UserID); err != nil {
			mediaError(c, err)
			return
		}
	}
	response.Success(c, gin.H{"current": h.Engine.Runtime.Record(), "defaults": media.RuntimeDefaults()})
}

func (h *MediaHandler) AdminRuntimeHistory(c *gin.Context) {
	if !requireMediaAdmin(c) {
		return
	}
	records, err := h.Engine.RuntimeHistory(c.Request.Context())
	if err != nil {
		mediaError(c, err)
		return
	}
	response.Success(c, records)
}

func (h *MediaHandler) AdminRuntimeStats(c *gin.Context) {
	if !requireMediaAdmin(c) {
		return
	}
	c.Header("Cache-Control", "no-store")
	stats := h.Engine.Runtime.Stats()
	stats["config"] = h.Engine.Runtime.Record().Values
	rows, err := h.Engine.Store.DB.QueryContext(c.Request.Context(), `
 SELECT account_id,count(*) FILTER(WHERE state='queued' AND settlement_state<>'manual_review'),
 count(*) FILTER(WHERE state='submitting' AND settlement_state<>'manual_review'),
 count(*) FILTER(WHERE state NOT IN ('queued','submitting') AND settlement_state<>'manual_review'),
 count(*) FILTER(WHERE settlement_state='manual_review'),
 coalesce(max(extract(epoch from now()-created_at)) FILTER(WHERE state='queued' AND settlement_state<>'manual_review'),0)::bigint
 FROM media_tasks WHERE settlement_state IN ('held','pending_usage','manual_review') GROUP BY account_id ORDER BY 2 DESC,1`)
	if err != nil {
		mediaError(c, err)
		return
	}
	defer func() { _ = rows.Close() }()
	accounts := []gin.H{}
	for rows.Next() {
		var account, queued, submitting, running, manual, oldest int64
		if err = rows.Scan(&account, &queued, &submitting, &running, &manual, &oldest); err != nil {
			mediaError(c, err)
			return
		}
		accounts = append(accounts, gin.H{"account": account, "queued": queued, "submitting": submitting, "running": running, "manual": manual, "oldest": oldest})
	}
	if err = rows.Err(); err != nil {
		mediaError(c, err)
		return
	}
	stats["accounts"] = accounts
	response.Success(c, stats)
}
