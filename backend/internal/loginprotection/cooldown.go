package loginprotection

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/netip"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cooldown struct {
	redis *redis.Client
	key   []byte
}

func NewCooldown(client *redis.Client, secret string) *Cooldown {
	return &Cooldown{redis: client, key: []byte(secret)}
}

func (c *Cooldown) Key(email string, addr netip.Addr) string {
	addr = addr.Unmap().WithZone("")
	source := addr.String()
	if addr.Is6() {
		source = netip.PrefixFrom(addr, 64).Masked().String()
	}
	hash := hmac.New(sha256.New, c.key)
	_, _ = hash.Write([]byte("sub2api login cooldown\x00" + NormalizeEmail(email) + "\x00" + source))
	return "login_protection:{" + hex.EncodeToString(hash.Sum(nil)) + "}"
}

type Attempt struct {
	Key   string
	token string
}

type ResetToken struct {
	Key string `json:"key"`
}

var ErrAttemptExpired = errors.New("login attempt lease expired")

const redisTime = `
local t = redis.call('TIME')
local now = tonumber(t[1]) * 1000 + math.floor(tonumber(t[2]) / 1000)
`

var beginAttempt = redis.NewScript(redisTime + `
local untilTime = tonumber(redis.call('HGET', KEYS[1], 'cooldown') or '0')
if untilTime > now then return untilTime - now end
if not redis.call('SET', KEYS[2], ARGV[1], 'NX', 'PX', 15000) then return -1 end
return 0
`)

var finishAttempt = redis.NewScript(redisTime + `
if redis.call('GET', KEYS[2]) ~= ARGV[1] then return -1 end
redis.call('DEL', KEYS[2])
if ARGV[2] == 'success' then
    redis.call('DEL', KEYS[1])
    return 0
end
if ARGV[2] ~= 'failure' then return 0 end

local threshold, retention, resetIdle = tonumber(ARGV[3]), tonumber(ARGV[4]), tonumber(ARGV[5])
local state = redis.call('HMGET', KEYS[1], 'failures', 'streak_until', 'tier', 'tier_until')
local failures = 1
if tonumber(state[2] or '0') > now then failures = tonumber(state[1]) + 1 end
local level = 0
if tonumber(state[4] or '0') > now then level = tonumber(state[3]) end
local streakUntil = now + retention
local tierUntil = level > 0 and (now + resetIdle) or 0
local cooldown = 0
if failures >= threshold then
    level = math.min(level + 1, #ARGV - 5)
    cooldown = tonumber(ARGV[5 + level])
    tierUntil = now + cooldown + resetIdle
    failures, streakUntil = 0, 0
end
redis.call('HSET', KEYS[1], 'failures', failures, 'streak_until', streakUntil,
    'tier', level, 'tier_until', tierUntil, 'cooldown', now + cooldown)
redis.call('PEXPIREAT', KEYS[1], math.max(streakUntil, tierUntil))
return cooldown
`)

func (c *Cooldown) Begin(ctx context.Context, key string) (Attempt, time.Duration, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return Attempt{}, 0, err
	}
	token := hex.EncodeToString(random[:])
	result, err := beginAttempt.Run(ctx, c.redis, []string{key, key + ":attempt"}, token).Int64()
	if err != nil {
		return Attempt{}, 0, err
	}
	if result < 0 {
		return Attempt{}, time.Second, nil
	}
	if result > 0 {
		return Attempt{}, time.Duration(result) * time.Millisecond, nil
	}
	return Attempt{Key: key, token: token}, 0, nil
}

type Outcome string

const (
	PasswordFailure  Outcome = "failure"
	LoginSuccess     Outcome = "success"
	TwoFactorPending Outcome = "pending"
	ReleaseAttempt   Outcome = "release"
)

func (c *Cooldown) Finish(ctx context.Context, attempt Attempt, outcome Outcome, settings Settings) (time.Duration, *ResetToken, error) {
	args := []any{attempt.token, string(outcome)}
	if outcome == PasswordFailure {
		args = append(args, settings.FailureThreshold, settings.FailureRetentionMin*60000, settings.ResetIdleMin*60000)
		for _, minutes := range settings.CooldownMinutes {
			args = append(args, minutes*60000)
		}
	}
	wait, err := finishAttempt.Run(ctx, c.redis, []string{attempt.Key, attempt.Key + ":attempt"}, args...).Int64()
	if err != nil {
		return 0, nil, err
	}
	if wait < 0 {
		return 0, nil, ErrAttemptExpired
	}
	if outcome == TwoFactorPending {
		return 0, &ResetToken{Key: attempt.Key}, nil
	}
	return time.Duration(wait) * time.Millisecond, nil, nil
}

func (c *Cooldown) ResetAfterTwoFactor(ctx context.Context, token *ResetToken) error {
	if token == nil {
		return nil
	}
	return c.redis.Del(ctx, token.Key).Err()
}
