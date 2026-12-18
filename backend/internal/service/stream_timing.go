package service

import (
	"os"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
)

var textTimingGroupID, _ = strconv.ParseInt(os.Getenv("SUB2API_TEXT_TIMING_GROUP"), 10, 64)

// sseStreamTiming measures events parsed from one upstream attempt. It only
// runs for the configured diagnostics group and never changes stream output.
type sseStreamTiming struct {
	ctx            *gin.Context
	startedAt      time.Time
	firstEvent     time.Time
	firstTextDelta time.Time
}

func newSSEStreamTiming(c *gin.Context, startedAt time.Time) *sseStreamTiming {
	if textTimingGroupID <= 0 || c == nil || c.Request == nil {
		return nil
	}
	group, _ := c.Request.Context().Value(ctxkey.Group).(*Group)
	if group == nil || group.ID != textTimingGroupID {
		return nil
	}
	return &sseStreamTiming{ctx: c, startedAt: startedAt}
}

func (t *sseStreamTiming) observeAnthropicEvent(event *apicompat.AnthropicStreamEvent) {
	if t == nil || !t.firstTextDelta.IsZero() {
		return
	}
	t.record(event.Type == "content_block_delta" && event.Delta != nil &&
		event.Delta.Type == "text_delta" && event.Delta.Text != "")
}

func (t *sseStreamTiming) observeAnthropicData(data, eventType string) {
	if t == nil || !t.firstTextDelta.IsZero() || data == "" || data == "[DONE]" {
		return
	}
	if eventType == "" {
		eventType = gjson.Get(data, "type").String()
	}
	delta := gjson.Get(data, "delta.text")
	t.record(eventType == "content_block_delta" && delta.Type == gjson.String &&
		delta.Str != "" && gjson.Get(data, "delta.type").String() == "text_delta")
}

func (t *sseStreamTiming) observeOpenAIData(data, eventType string) {
	if t == nil || data == "" || data == "[DONE]" {
		return
	}
	if eventType == "" {
		eventType = gjson.Get(data, "type").String()
	}
	textDelta := false
	if t.firstTextDelta.IsZero() {
		if eventType == "response.output_text.delta" {
			delta := gjson.Get(data, "delta")
			textDelta = delta.Type == gjson.String && delta.Str != ""
		} else {
			for _, choice := range gjson.Get(data, "choices").Array() {
				delta := choice.Get("delta.content")
				if delta.Type == gjson.String && delta.Str != "" {
					textDelta = true
					break
				}
			}
		}
	}
	t.record(textDelta)
}

func (t *sseStreamTiming) record(textDelta bool) {
	if t.firstEvent.IsZero() {
		t.firstEvent = time.Now()
	}
	if textDelta && t.firstTextDelta.IsZero() {
		t.firstTextDelta = time.Now()
	}
}

func (t *sseStreamTiming) log() {
	if t == nil || t.firstEvent.IsZero() {
		return
	}
	fields := []zap.Field{
		zap.Int64("forward_to_first_sse_event_ms", t.firstEvent.Sub(t.startedAt).Milliseconds()),
		zap.Bool("visible_text_delta_observed", !t.firstTextDelta.IsZero()),
	}
	if !t.firstTextDelta.IsZero() {
		fields = append(fields, zap.Int64("forward_to_first_visible_text_delta_ms", t.firstTextDelta.Sub(t.startedAt).Milliseconds()))
	}
	logger.FromContext(t.ctx.Request.Context()).Info("gateway.upstream_sse_timing", fields...)
}
