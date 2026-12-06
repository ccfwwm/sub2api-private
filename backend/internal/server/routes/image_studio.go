package routes

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/middleware"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const imageStudioCodeTTL = time.Minute

type ImageStudioConfig struct {
	Origin string
	secret string
}

func LoadImageStudioConfig() ImageStudioConfig {
	origin := strings.TrimSpace(os.Getenv("IMAGE_STUDIO_ORIGIN"))
	secret := strings.TrimSpace(os.Getenv("IMAGE_STUDIO_SECRET"))
	if origin == "" && secret == "" {
		dataDir := strings.TrimSpace(os.Getenv("DATA_DIR"))
		if dataDir == "" {
			dataDir = "/app/data"
		}
		var settings struct {
			Origin string `json:"origin"`
			Secret string `json:"secret"`
		}
		root, err := os.OpenRoot(dataDir)
		if err != nil {
			return ImageStudioConfig{}
		}
		defer func() { _ = root.Close() }()
		data, err := root.ReadFile(".image-studio.json")
		if err != nil || json.Unmarshal(data, &settings) != nil {
			return ImageStudioConfig{}
		}
		origin = strings.TrimSpace(settings.Origin)
		secret = strings.TrimSpace(settings.Secret)
	}
	origin = strings.TrimRight(origin, "/")
	if !validImageStudioOrigin(origin, secret) {
		return ImageStudioConfig{}
	}
	return ImageStudioConfig{Origin: origin, secret: secret}
}

func validImageStudioOrigin(origin, secret string) bool {
	u, err := url.Parse(origin)
	if len(secret) < 32 || err != nil || u.Hostname() == "" || u.User != nil ||
		u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
		strings.ContainsAny(origin, " ;\\\t\r\n") {
		return false
	}
	host := u.Hostname()
	loopback := host == "localhost" || host == "127.0.0.1" || host == "::1"
	supportedScheme := u.Scheme == "https" || (u.Scheme == "http" && loopback)
	if !supportedScheme {
		return false
	}
	return true
}

type imageStudioIdentity struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

func imageStudioRedisKey(code string) string {
	digest := sha256.Sum256([]byte(code))
	return "image-studio:code:" + hex.EncodeToString(digest[:])
}

func validImageStudioCode(code string) bool {
	if len(code) != base64.RawURLEncoding.EncodedLen(32) {
		return false
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(code)
	return err == nil && len(decoded) == 32
}

func RegisterImageStudioRoutes(
	v1 *gin.RouterGroup,
	cfg ImageStudioConfig,
	jwtAuth servermiddleware.JWTAuthMiddleware,
	settings *service.SettingService,
	client *redis.Client,
) {
	if cfg.Origin == "" || client == nil {
		return
	}
	routes := v1.Group("/image-studio")
	routes.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	})
	routes.GET("/config", func(c *gin.Context) {
		response.Success(c, gin.H{"enabled": true, "origin": cfg.Origin})
	})
	limiter := middleware.NewRateLimiter(client)
	routes.POST("/handoff", gin.HandlerFunc(jwtAuth), servermiddleware.BackendModeUserGuard(settings),
		limiter.LimitWithOptions("image-studio-handoff", 60, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), func(c *gin.Context) {
			subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
			email := c.GetString(servermiddleware.ContextKeyAuthEmail)
			role, _ := servermiddleware.GetUserRoleFromContext(c)
			if !ok || subject.UserID <= 0 || email == "" {
				response.Unauthorized(c, "User not authenticated")
				return
			}
			random := make([]byte, 32)
			if _, err := rand.Read(random); err != nil {
				response.Error(c, http.StatusServiceUnavailable, "Image Studio is temporarily unavailable")
				return
			}
			code := base64.RawURLEncoding.EncodeToString(random)
			identity := imageStudioIdentity{UserID: strconv.FormatInt(subject.UserID, 10), Email: email, Role: role, Status: "active"}
			payload, err := json.Marshal(identity)
			if err != nil {
				response.Error(c, http.StatusInternalServerError, "Image Studio identity could not be encoded")
				return
			}
			saved, err := client.SetNX(c.Request.Context(), imageStudioRedisKey(code), payload, imageStudioCodeTTL).Result()
			if err != nil || !saved {
				response.Error(c, http.StatusServiceUnavailable, "Image Studio is temporarily unavailable")
				return
			}
			response.Success(c, gin.H{"code": code, "callback_url": cfg.Origin + "/api/auth/sub2api/callback"})
		})

	routes.POST("/exchange", func(c *gin.Context) {
		scheme, supplied, ok := strings.Cut(c.GetHeader("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare([]byte(supplied), []byte(cfg.secret)) != 1 {
			response.Unauthorized(c, "Invalid integration credential")
			return
		}
		var input struct {
			Code string `json:"code"`
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		if err := c.ShouldBindJSON(&input); err != nil || !validImageStudioCode(input.Code) {
			response.BadRequest(c, "Invalid image studio code")
			return
		}
		payload, err := client.GetDel(c.Request.Context(), imageStudioRedisKey(input.Code)).Bytes()
		if errors.Is(err, redis.Nil) {
			response.Error(c, http.StatusGone, "Image Studio code expired or already used")
			return
		}
		if err != nil {
			response.Error(c, http.StatusServiceUnavailable, "Image Studio is temporarily unavailable")
			return
		}
		var identity imageStudioIdentity
		if err := json.Unmarshal(payload, &identity); err != nil {
			response.Error(c, http.StatusInternalServerError, "Invalid Image Studio identity")
			return
		}
		response.Success(c, identity)
	})
}
