package service

import (
	"slices"
	"sort"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

func normalizeRegistrationProject(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) > 64 {
		return ""
	}
	for _, r := range value {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return ""
		}
	}
	return value
}

// registrationProjectRoles intentionally exposes only ordinary project roles.
// VIP, free and special-price roles are never granted from a client-controlled
// project_code. They must be assigned by an invitation, an administrator, or a
// trusted server-side flow.
func registrationProjectRoles(project string) ([]string, bool) {
	switch project {
	case "":
		return nil, true
	case "zerowallscience", "compainexus":
		return []string{project}, true
	default:
		return nil, false
	}
}

func normalizeBusinessRoles(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "" || len([]rune(value)) > 64 {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func unionInt64Set(values ...[]int64) []int64 {
	seen := make(map[int64]struct{})
	for _, list := range values {
		for _, value := range list {
			if value > 0 {
				seen[value] = struct{}{}
			}
		}
	}
	result := make([]int64, 0, len(seen))
	for value := range seen {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

// Only explicit grants live in user_allowed_groups. Evaluate roles at request
// time so a group edit never rewrites user rows and expiry also works on cache hits.
func (u *User) ActiveBusinessRoles(now time.Time) []string {
	var roles []string
	for _, role := range u.BusinessRoles {
		if end, ok := u.BusinessRoleExpiries[role]; !ok || now.Before(end) {
			roles = append(roles, role)
		}
	}
	return roles
}

func (u *User) HasGroupRole(g *Group, now time.Time) bool {
	if g == nil || g.IsSubscriptionType() || len(g.BusinessRoles) == 0 {
		return false
	}
	for _, role := range u.BusinessRoles {
		if end, ok := u.BusinessRoleExpiries[role]; ok && !now.Before(end) {
			continue
		}
		if slices.Contains(g.BusinessRoles, role) {
			return true
		}
	}
	return false
}

func (u *User) CanUseStandardGroup(g *Group) bool {
	return g != nil && !g.IsSubscriptionType() && (u.CanBindGroup(g.ID, g.IsExclusive) || u.HasGroupRole(g, time.Now()))
}

func validExpiries[K comparable](keys []K, dates map[K]time.Time) map[K]time.Time {
	result := map[K]time.Time{}
	for _, k := range keys {
		if end, ok := dates[k]; ok {
			result[k] = end.UTC()
		}
	}
	return result
}

func (g *Group) IsFreeGroup() bool {
	return g != nil && g.FreeGroup && g.IsExclusive && !g.IsSubscriptionType()
}

func validateGroupGrants(g *Group) error {
	if len(g.BusinessRoles) == 0 && !g.FreeGroup {
		return nil
	}
	if g.IsSubscriptionType() {
		return infraerrors.BadRequest("INVALID_ROLE_GROUP", "角色授权和免费分组仅支持标准分组")
	}
	if g.FreeGroup {
		for _, role := range g.BusinessRoles {
			if publicProjectRole(role) {
				return infraerrors.BadRequest("PUBLIC_FREE_ROLE", "免费分组需绑定管理员授予的角色或单独授权")
			}
		}
	}
	g.IsExclusive = true
	return nil
}

func publicProjectRole(role string) bool {
	return role == "zerowallscience" || role == "compainexus" || strings.HasPrefix(role, "project_")
}
