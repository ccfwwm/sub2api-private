package handler

import (
	"context"
	"log/slog"
	"net/http/httptrace"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

var timingGroup, _ = strconv.ParseInt(os.Getenv("SUB2API_TEXT_TIMING_GROUP"), 10, 64)

// Attach only to the upstream context for this attempt. Already-pooled
// connections still emit GotConn. No headers, URLs or prompt text are logged.
func textAttemptTiming(c *gin.Context, gid *int64, account int64, start, forward time.Time) (context.Context, func(*service.OpenAIForwardResult, error)) {
	ctx := c.Request.Context()
	if gid == nil || timingGroup <= 0 || *gid != timingGroup {
		return ctx, func(*service.OpenAIForwardResult, error) {}
	}
	var conn, header atomic.Int64
	conn.Store(-1)
	header.Store(-1)
	attempts := c.GetInt("text_timing_attempts") + 1
	c.Set("text_timing_attempts", attempts)
	retryGap := int64(0)
	if last := c.GetTime("text_timing_last_attempt_end"); !last.IsZero() {
		retryGap = forward.Sub(last).Milliseconds()
	}
	trace := httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		GotConn:              func(httptrace.GotConnInfo) { conn.CompareAndSwap(-1, time.Since(forward).Milliseconds()) },
		GotFirstResponseByte: func() { header.CompareAndSwap(-1, time.Since(forward).Milliseconds()) },
	})
	return trace, func(result *service.OpenAIForwardResult, err error) {
		c.Set("text_timing_last_attempt_end", time.Now())
		attrs := []any{"between_attempts_ms", retryGap, "group_id", *gid, "account_id", account, "attempt", attempts, "before_forward_ms", forward.Sub(start).Milliseconds(), "account_slot_ms", c.GetInt64("text_timing_slot_ms"), "forward_to_connection_ms", conn.Load(), "forward_to_headers_ms", header.Load(), "succeeded", err == nil}
		if result != nil && result.FirstTokenMs != nil {
			attrs = append(attrs, "forward_to_first_token_ms", *result.FirstTokenMs, "request_to_first_token_ms", forward.Sub(start).Milliseconds()+int64(*result.FirstTokenMs))
		}
		slog.InfoContext(ctx, "text_attempt_timing", attrs...)
	}
}
