package handler

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/media"
	"github.com/gin-gonic/gin"
)

type directTicket struct {
	Purpose string
	Task    string
	Key     string
	MIME    string
}

func (ticket directTicket) filename() string {
	extension := map[string]string{
		"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp", "image/gif": "gif", "image/avif": "avif",
		"video/mp4": "mp4", "video/webm": "webm", "video/quicktime": "mov", "video/x-matroska": "mkv",
		"audio/mpeg": "mp3", "audio/mp3": "mp3", "audio/wav": "wav", "audio/x-wav": "wav", "audio/ogg": "ogg",
		"audio/mp4": "m4a", "audio/aac": "aac", "audio/flac": "flac", "audio/webm": "webm",
	}[ticket.MIME]
	if extension == "" {
		return ""
	}
	hash := sha256.Sum256([]byte(ticket.Task + "\x00" + ticket.Key))
	return fmt.Sprintf("%x.%s", hash[:16], extension)
}

func (h *MediaHandler) directLinks(c *gin.Context, tasks ...*media.Task) {
	if h.Engine.Blobs == nil {
		return
	}
	var origin string
	for _, task := range tasks {
		if task.Status != "completed" {
			continue
		}
		for index := range task.Artifacts {
			artifact := &task.Artifacts[index]
			if !artifact.Available || artifact.ExpiresAt == nil || artifact.Key == "" {
				continue
			}
			ticket := directTicket{"direct-file-v1", task.ID, artifact.Key, artifact.MIME}
			filename := ticket.filename()
			if filename == "" {
				continue
			}
			if origin == "" {
				var base string
				if h.Engine.Store.DB.QueryRowContext(c.Request.Context(), "SELECT value FROM settings WHERE key='api_base_url'").Scan(&base) != nil {
					return
				}
				parsed, err := url.Parse(strings.TrimSpace(base))
				if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
					return
				}
				origin = "https://" + parsed.Host
			}
			raw, err := json.Marshal(ticket)
			if err != nil {
				continue
			}
			sealed, err := h.Engine.Blobs.SealAccess(raw)
			if err != nil {
				continue
			}
			artifact.URL = origin + "/media/files/" + filename + "?access=" + base64.RawURLEncoding.EncodeToString(sealed)
			artifact.URLExpiresAt = artifact.ExpiresAt
			c.Header("Cache-Control", "private, no-store")
		}
	}
}
func (h *MediaHandler) DirectFile(c *gin.Context) {
	token := c.Query("access")
	download := c.Query("download") == "1"
	c.Request.URL.RawQuery = ""
	if download {
		c.Request.URL.RawQuery = "download=1"
	}
	c.Request.RequestURI = c.Request.URL.RequestURI()
	c.Header("Cache-Control", "private, no-store")
	c.Header("Referrer-Policy", "no-referrer")
	if token == "" || len(token) > 4096 {
		c.AbortWithStatus(404)
		return
	}
	sealed, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		c.AbortWithStatus(404)
		return
	}
	raw, err := h.Engine.Blobs.OpenAccess(sealed)
	var ticket directTicket
	if err != nil || json.Unmarshal(raw, &ticket) != nil || ticket.Purpose != "direct-file-v1" || ticket.Key == "" || ticket.filename() == "" || ticket.filename() != c.Param("filename") {
		c.AbortWithStatus(404)
		return
	}
	c.Params = append(c.Params, gin.Param{Key: "key", Value: ticket.Key})
	h.serveFile(c, media.StoredTask{ID: ticket.Task, State: "completed"}, ticket.MIME)
}
