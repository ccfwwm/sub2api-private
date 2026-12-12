package service

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

const ImageDigestPrefix = "giw:sha256:"

func IsImageDigest(value string) bool {
	return strings.HasPrefix(value, ImageDigestPrefix)
}

func ImageDigest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return ImageDigestPrefix + hex.EncodeToString(sum[:])
}

func DisplayImageKey(stored string) string {
	if IsImageDigest(stored) {
		return ""
	}
	return stored
}

// Only invalidation receives stored keys. Authentication always hashes the presented value.
func (s *APIKeyService) storedKeyCacheID(stored string) string {
	if IsImageDigest(stored) {
		return strings.TrimPrefix(stored, ImageDigestPrefix)
	}
	return s.authCacheKey(stored)
}
