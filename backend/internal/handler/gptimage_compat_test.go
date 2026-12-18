package handler

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/media"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGPTImageBothDomains(t *testing.T) {
	h := new(MediaHandler)
	task := media.StoredTask{ID: "mt_a", Created: time.Unix(100, 0), State: "queued"}
	task.Snapshot.Request.Operation = "image_edit"
	var first string
	for _, domain := range []string{"image.aicodeme.xyz", "code.aicodeme.xyz"} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "https://"+domain+"/v1/images/edits/async", nil)
		p := map[string]any{"image_url": "https://example.org/test.png", "client_task_id": "client-test", "response_format": "b64_json"}
		opt, err := legacyImageParams(c, p, "image_edit")
		require.NoError(t, err)
		require.Equal(t, "client-test", opt.clientID)
		require.True(t, opt.async)
		require.NotContains(t, p, "client_task_id")
		require.Contains(t, p, "images")
		h.respondLegacyImage(c, task, *opt)
		require.Equal(t, 200, w.Code)
		require.Contains(t, w.Body.String(), "task_e_")
		if first == "" {
			first = w.Header().Get("X-Task-ID")
		}
		require.Equal(t, first, w.Header().Get("X-Task-ID"))
	}
}

func TestGPTImageDisconnectAndStream(t *testing.T) {
	h := new(MediaHandler)
	for _, state := range []string{"queued", "failed"} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		ctx, cancel := context.WithCancel(context.Background())
		c.Request = httptest.NewRequest("POST", "/v1/images/generations", nil).WithContext(ctx)
		cancel()
		h.respondLegacyImage(c, media.StoredTask{ID: "mt_test", State: state}, legacyImageOptions{stream: true})
		if state == "failed" {
			require.Contains(t, w.Body.String(), "[DONE]")
			require.Contains(t, w.Body.String(), "event: error")
		} else {
			require.Contains(t, w.Body.String(), "image_generation.in_progress")
		}
	}
	require.Equal(t, "success", imageStatus(media.StoredTask{State: "completed", Settlement: "settled"}))
	require.Equal(t, "running", imageStatus(media.StoredTask{State: "completed", Settlement: "pending_usage"}))
}
