package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// Both domains terminate at the same instance. Never try another origin after dispatch.
func (h *MediaHandler) LegacyImageProxy() gin.HandlerFunc {
	origin := strings.TrimSpace(os.Getenv("SUB2API_GPTIMAGE_LEGACY_ORIGIN"))
	if origin == "" {
		return func(*gin.Context) {}
	}
	target, err := url.Parse(origin)
	if err != nil || target.User != nil || target.Hostname() == "" || target.RawQuery != "" || target.Fragment != "" || target.Path != "" && target.Path != "/" ||
		target.Scheme != "https" && (target.Scheme != "http" || target.Hostname() != "127.0.0.1" && target.Hostname() != "::1") ||
		strings.EqualFold(strings.TrimSuffix(target.Hostname(), "."), "image.aicodeme.xyz") ||
		strings.EqualFold(strings.TrimSuffix(target.Hostname(), "."), "code.aicodeme.xyz") {
		return func(c *gin.Context) {
			if imageProxyPath(c.FullPath()) {
				c.AbortWithStatus(http.StatusServiceUnavailable)
			}
		}
	}
	proxy := &httputil.ReverseProxy{}
	proxy.Rewrite = func(r *httputil.ProxyRequest) {
		r.SetURL(target)
		r.Out.Header.Del("Cookie")
		r.Out.Header.Del("X-Api-Key")
		r.Out.Header.Del("X-Goog-Api-Key")
	}
	proxy.FlushInterval = -1
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, _ error) { w.WriteHeader(http.StatusBadGateway) }
	h.legacyProxy = proxy
	return func(c *gin.Context) {
		if !imageProxyPath(c.FullPath()) {
			return
		}
		auth := strings.Fields(c.GetHeader("Authorization"))
		if len(auth) != 2 || !strings.EqualFold(auth[0], "Bearer") || service.IsImageDigest(auth[1]) {
			return
		}
		ctx := c.Request.Context()
		var active bool
		err := h.db.QueryRowContext(ctx, `SELECT m.activated_at IS NOT NULL FROM gptimage_keys m
   JOIN api_keys k ON k.id=m.api_key_id JOIN users u ON u.id=k.user_id
   WHERE k.key IN ($1,$2) AND u.id=m.user_id AND k.group_id=m.group_id AND u.deleted_at IS NULL
   AND u.status='active' AND k.deleted_at IS NULL AND (m.activated_at IS NOT NULL OR k.status='inactive')`,
			auth[1], service.ImageDigest(auth[1])).Scan(&active)
		if errors.Is(err, sql.ErrNoRows) {
			return
		}
		if err != nil {
			c.AbortWithStatus(503)
			return
		}
		if active {
			return
		}
		c.Abort()
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

func imageProxyPath(path string) bool {
	switch path {
	case "/v1/images/generations", "/v1/images/edits", "/v1/images/generations/async", "/v1/images/edits/async",
		"/v1/image-tasks", "/v1/image-tasks/:id", "/v1/images/generations/:id", "/v1/balance", "/v1/key-balance", "/v1/models":
		return true
	}
	return false
}
