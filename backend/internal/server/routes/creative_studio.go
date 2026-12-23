package routes

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/middleware"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type CreativeStudioConfig struct {
	Origin            string
	Origins           map[string]string
	Callbacks         map[string]string
	secret            string
	keySecret         string
	presentonSecret   string
	compainexusSecret string
}

func LoadCreativeStudioConfig() CreativeStudioConfig {
	var cfg CreativeStudioConfig
	cfg.Origin = strings.TrimRight(strings.TrimSpace(os.Getenv("CREATIVE_STUDIO_ORIGIN")), "/")
	cfg.Origins = map[string]string{}
	cfg.Callbacks = map[string]string{}
	if cfg.Origin != "" {
		cfg.Origins["canvas"] = cfg.Origin
		cfg.Callbacks["canvas"] = "/api/studio/callback"
	}
	for _, raw := range strings.Split(os.Getenv("CREATIVE_STUDIO_EXTRA_ORIGINS"), ",") {
		parts := strings.SplitN(strings.TrimSpace(raw), "=", 2)
		if len(parts) == 2 {
			name := strings.TrimSpace(parts[0])
			origin := strings.TrimRight(strings.TrimSpace(parts[1]), "/")
			if (name == "presenton" || name == "compainexus") && origin != "" {
				cfg.Origins[name] = origin
			}
		}
	}
	for _, raw := range strings.Split(os.Getenv("CREATIVE_STUDIO_CALLBACK_PATHS"), ",") {
		parts := strings.SplitN(strings.TrimSpace(raw), "=", 2)
		if len(parts) == 2 {
			name := strings.TrimSpace(parts[0])
			path := strings.TrimSpace(parts[1])
			if (name == "presenton" || name == "compainexus") && validCreativeStudioCallbackPath(path) {
				cfg.Callbacks[name] = path
			}
		}
	}
	cfg.secret = strings.TrimSpace(os.Getenv("CREATIVE_STUDIO_SECRET"))
	cfg.keySecret = strings.TrimSpace(os.Getenv("CREATIVE_STUDIO_KEY_SECRET"))
	cfg.presentonSecret = strings.TrimSpace(os.Getenv("CREATIVE_STUDIO_PRESENTON_SECRET"))
	cfg.compainexusSecret = strings.TrimSpace(os.Getenv("CREATIVE_STUDIO_COMPAINEXUS_SECRET"))
	if len(cfg.presentonSecret) < 32 || cfg.presentonSecret == cfg.secret || cfg.presentonSecret == cfg.keySecret || cfg.Callbacks["presenton"] != "/api/v1/auth/sub2api/callback" {
		delete(cfg.Origins, "presenton")
		cfg.presentonSecret = ""
	}
	if len(cfg.compainexusSecret) < 32 || cfg.compainexusSecret == cfg.secret || cfg.compainexusSecret == cfg.keySecret || cfg.compainexusSecret == cfg.presentonSecret || cfg.Callbacks["compainexus"] != "/api/compai/auth/sub2api/callback" {
		delete(cfg.Origins, "compainexus")
		cfg.compainexusSecret = ""
	}
	for _, origin := range cfg.Origins {
		if !validImageStudioOrigin(origin, cfg.secret) {
			return CreativeStudioConfig{}
		}
	}
	if cfg.Origin == "" || len(cfg.keySecret) < 32 || cfg.secret == cfg.keySecret {
		return CreativeStudioConfig{}
	}
	return cfg
}

func studioApplication(c *gin.Context) string {
	if name := c.GetHeader("X-Creative-Studio-Application"); name != "" {
		return name
	}
	return "canvas"
}

func studioSecret(cfg CreativeStudioConfig, application string) string {
	switch application {
	case "presenton":
		return cfg.presentonSecret
	case "compainexus":
		return cfg.compainexusSecret
	default:
		return cfg.secret
	}
}

type creativeStudioGrant struct {
	Application   string
	Authorization string
	Binding       *service.SessionBinding
	State         string
	ExpiresAt     time.Time
}

func validCreativeStudioCallbackPath(path string) bool {
	return strings.HasPrefix(path, "/") &&
		!strings.HasPrefix(path, "//") &&
		!strings.Contains(path, "\\") &&
		!strings.ContainsAny(path, "?#") &&
		!strings.Contains(path, "..")
}

func studioToken() (string, error) {
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(random), nil
}

func studioRedisKey(kind, token string) string {
	return "creative-studio:" + kind + ":" + fmt.Sprintf("%x", sha256.Sum256([]byte(token)))
}

func RegisterCreativeStudioRoutes(v1 *gin.RouterGroup, cfg CreativeStudioConfig, app *config.Config, h *handler.Handlers, jwtAuth servermiddleware.JWTAuthMiddleware, settings *service.SettingService, keys *service.APIKeyService, client *redis.Client) {
	if cfg.Origin == "" || client == nil {
		return
	}
	if len(cfg.Origins) == 0 {
		cfg.Origins = map[string]string{"canvas": cfg.Origin}
	}
	if len(cfg.Callbacks) == 0 {
		cfg.Callbacks = map[string]string{"canvas": "/api/studio/callback"}
	}
	studio := v1.Group("/creative-studio", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	})
	studio.GET("/config", func(c *gin.Context) {
		response.Success(c, gin.H{"enabled": true, "origin": cfg.Origin, "origins": cfg.Origins})
	})
	limiter := middleware.NewRateLimiter(client)
	studio.POST("/handoff", gin.HandlerFunc(jwtAuth), servermiddleware.BackendModeUserGuard(settings),
		limiter.LimitWithOptions("creative-studio-handoff", 60, time.Minute, middleware.RateLimitOptions{FailureMode: middleware.RateLimitFailClose}),
		func(c *gin.Context) {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
			var input struct {
				State        string `json:"state"`
				Application  string `json:"application"`
				CallbackPath string `json:"callback_path"`
				TargetOrigin string `json:"target_origin"`
			}
			expires, ok := c.Get(servermiddleware.ContextKeyAuthExpiry)
			deadline, valid := expires.(time.Time)
			if !ok || !valid || !deadline.After(time.Now()) || c.ShouldBindJSON(&input) != nil || !validImageStudioCode(input.State) {
				response.BadRequest(c, "Invalid creative studio request")
				return
			}
			application := strings.TrimSpace(input.Application)
			if application == "" {
				application = "canvas"
			}
			origin, configured := cfg.Origins[application]
			if !configured || origin == "" || (input.TargetOrigin != "" && input.TargetOrigin != origin) {
				response.BadRequest(c, "Invalid creative studio application")
				return
			}
			callbackPath := input.CallbackPath
			if callbackPath == "" {
				callbackPath = cfg.Callbacks[application]
			}
			if callbackPath == "" || callbackPath != cfg.Callbacks[application] || !validCreativeStudioCallbackPath(callbackPath) {
				response.BadRequest(c, "Invalid creative studio callback")
				return
			}
			code, err := studioToken()
			grant := creativeStudioGrant{
				Application:   application,
				Authorization: c.GetHeader("Authorization"),
				Binding:       service.SessionBindingFromContext(c.Request.Context()),
				State:         input.State,
				ExpiresAt:     deadline,
			}
			payload, marshalErr := json.Marshal(grant)
			if err != nil || marshalErr != nil || !client.SetNX(c.Request.Context(), studioRedisKey("code", code), payload, imageStudioCodeTTL).Val() {
				response.Error(c, http.StatusServiceUnavailable, "Creative studio is temporarily unavailable")
				return
			}
			response.Success(c, gin.H{"code": code, "callback_url": origin + callbackPath})
		})
	internal := studio.Group("", func(c *gin.Context) {
		name := studioApplication(c)
		secret := studioSecret(cfg, name)
		if cfg.Origins[name] == "" || len(secret) < 32 || subtle.ConstantTimeCompare([]byte(c.GetHeader("Authorization")), []byte("Bearer "+secret)) != 1 {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	})
	internal.POST("/exchange", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		var input struct {
			Code  string `json:"code"`
			State string `json:"state"`
		}
		if c.ShouldBindJSON(&input) != nil || !validImageStudioCode(input.Code) || !validImageStudioCode(input.State) {
			response.BadRequest(c, "Invalid creative studio code")
			return
		}
		ctx := c.Request.Context()
		payload, err := client.GetDel(ctx, studioRedisKey("code", input.Code)).Bytes()
		if errors.Is(err, redis.Nil) {
			response.Error(c, http.StatusGone, "Creative studio code expired or already used")
			return
		}
		if err != nil {
			response.Error(c, http.StatusServiceUnavailable, "Creative studio is temporarily unavailable")
			return
		}
		var grant creativeStudioGrant
		if json.Unmarshal(payload, &grant) != nil || grant.Application != studioApplication(c) || grant.State != input.State || !grant.ExpiresAt.After(time.Now()) {
			response.Unauthorized(c, "Invalid creative studio grant")
			return
		}
		token, err := studioToken()
		if err != nil || !client.SetNX(ctx, studioRedisKey("grant", token), payload, time.Until(grant.ExpiresAt)).Val() {
			response.Error(c, http.StatusServiceUnavailable, "Creative studio is temporarily unavailable")
			return
		}
		response.Success(c, gin.H{"grant": token})
	})
	authorized := internal.Group("", func(c *gin.Context) {
		token := c.GetHeader("X-Creative-Studio-Grant")
		if !validImageStudioCode(token) {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		ctx := c.Request.Context()
		payload, err := client.Get(ctx, studioRedisKey("grant", token)).Bytes()
		var grant creativeStudioGrant
		switch {
		case errors.Is(err, redis.Nil):
			c.AbortWithStatus(http.StatusUnauthorized)
		case err != nil || json.Unmarshal(payload, &grant) != nil:
			c.AbortWithStatus(http.StatusServiceUnavailable)
		case (grant.Application != studioApplication(c) && (grant.Application != "" || studioApplication(c) != "canvas")) || !grant.ExpiresAt.After(time.Now()):
			c.AbortWithStatus(http.StatusUnauthorized)
		default:
			c.Request.Header.Set("Authorization", grant.Authorization)
			c.Request = c.Request.WithContext(service.WithSessionBinding(ctx, grant.Binding))
			c.Next()
		}
	}, gin.HandlerFunc(jwtAuth), servermiddleware.BackendModeUserGuard(settings), func(c *gin.Context) {
		if expected := c.GetHeader("X-Creative-Studio-User"); expected != "" {
			subject, _ := servermiddleware.GetAuthSubjectFromContext(c)
			if expected != strconv.FormatInt(subject.UserID, 10) {
				c.AbortWithStatus(http.StatusConflict)
				return
			}
		}
		c.Next()
	})
	authorized.GET("/session", func(c *gin.Context) {
		subject, _ := servermiddleware.GetAuthSubjectFromContext(c)
		response.Success(c, gin.H{"user_id": strconv.FormatInt(subject.UserID, 10), "email": c.GetString(servermiddleware.ContextKeyAuthEmail)})
	})
	authorized.POST("/logout", func(c *gin.Context) {
		token := c.GetHeader("X-Creative-Studio-Grant")
		if err := client.Del(c.Request.Context(), studioRedisKey("grant", token)).Err(); err != nil {
			response.Error(c, http.StatusServiceUnavailable, "Creative studio is temporarily unavailable")
			return
		}
		c.Status(http.StatusNoContent)
	})
	authorized.GET("/account", h.User.GetCreativeStudioAccount)
	authorized.GET("/identity", func(c *gin.Context) {
		if studioApplication(c) != "compainexus" {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		h.User.GetProjectIdentity(c)
	})
	authorized.GET("/groups", h.APIKey.GetAvailableGroups)
	authorized.GET("/rates", h.APIKey.GetUserGroupRates)
	authorized.GET("/pricing", h.ModelPlaza.Get)
	withGroup := func(action func(*gin.Context, *service.Group)) gin.HandlerFunc {
		return func(c *gin.Context) {
			id, err := strconv.ParseInt(c.Param("id"), 10, 64)
			if err != nil || id <= 0 {
				response.BadRequest(c, "Invalid group")
				return
			}
			subject, _ := servermiddleware.GetAuthSubjectFromContext(c)
			groups, err := keys.GetAvailableGroups(c.Request.Context(), subject.UserID)
			if err != nil {
				response.ErrorFrom(c, err)
				return
			}
			index := slices.IndexFunc(groups, func(group service.Group) bool { return group.ID == id })
			if index < 0 {
				response.Error(c, http.StatusForbidden, "当前账号无权使用这个分组")
				return
			}
			action(c, &groups[index])
		}
	}
	authorized.GET("/groups/:id/models", withGroup(func(c *gin.Context, group *service.Group) {
		c.Header("X-Creative-Studio-Group-Platform", group.Platform)
		// 模型目录只需要已授权的分组，不创建或使用计费密钥。
		c.Set(string(servermiddleware.ContextKeyAPIKey), &service.APIKey{GroupID: &group.ID, Group: group})
		if h.Media != nil {
			h.Media.AttachRouting(c)
			h.Media.Models(c, h.Gateway.Models)
			return
		}
		h.Gateway.Models(c)
	}))
	authorized.POST("/groups/:id/key", withGroup(func(c *gin.Context, group *service.Group) {
		id := group.ID
		subject, _ := servermiddleware.GetAuthSubjectFromContext(c)
		ctx := c.Request.Context()
		mac := hmac.New(sha256.New, []byte(cfg.keySecret))
		name := "词元创意坊"
		if studioApplication(c) == "compainexus" {
			name = "CompaiNexus"
			_, _ = mac.Write([]byte("compainexus:"))
		}
		if studioApplication(c) == "presenton" {
			name = "词元PPT"
			_, _ = mac.Write([]byte("presenton:"))
		}
		fmt.Fprintf(mac, "creative-studio:user:%d:group:%d", subject.UserID, id)
		raw := app.Default.APIKeyPrefix + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
		key, err := keys.GetByKey(ctx, raw)
		if errors.Is(err, service.ErrAPIKeyNotFound) && c.Query("create") == "1" {
			key, err = keys.Create(ctx, subject.UserID, service.CreateAPIKeyRequest{GroupID: &id, CustomKey: &raw, Name: name})
			if err != nil {
				// The unique key covers concurrent requests and a lost create response.
				if existing, lookupErr := keys.GetByKey(ctx, raw); lookupErr == nil {
					key, err = existing, nil
				}
			}
		}
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		if key.UserID != subject.UserID || key.GroupID == nil || *key.GroupID != id {
			response.Error(c, http.StatusConflict, "创意坊密钥的分组已变更，请在词元互联恢复原分组")
			return
		}
		switch {
		case key.IsExpired():
			response.Error(c, http.StatusConflict, "创意坊密钥已过期，请在词元互联检查")
		case key.IsQuotaExhausted():
			response.Error(c, http.StatusConflict, "创意坊密钥额度已用尽，请在词元互联检查")
		case key.Status != service.StatusActive:
			response.Error(c, http.StatusConflict, "创意坊密钥已停用，请在词元互联检查")
		default:
			response.Success(c, gin.H{"key": raw})
		}
	}))
}
