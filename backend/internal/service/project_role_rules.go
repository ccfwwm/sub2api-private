package service

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const projectRoleRulesKey = "project_role_rules"

// VerifiedProjectEmailSource distinguishes successful email verification at
// signup from an email identity created without an ownership challenge.
const VerifiedProjectEmailSource = "verified_project_signup"

type ProjectRoleRule struct {
	Project        string   `json:"project_code"`
	Source         string   `json:"signup_source"`
	Domain         string   `json:"email_domain"`
	AttributeID    int64    `json:"attribute_id"`
	AttributeValue string   `json:"attribute_value"`
	Priority       int      `json:"priority"`
	Roles          []string `json:"roles"`
	Days           int      `json:"days"`
}

func (s *SettingService) ProjectRoleRules(ctx context.Context) ([]ProjectRoleRule, error) {
	rules := []ProjectRoleRule{}
	raw, err := s.settingRepo.GetValue(ctx, projectRoleRulesKey)
	if errors.Is(err, ErrSettingNotFound) {
		return rules, nil
	}
	if err != nil {
		return nil, err
	}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &rules); err != nil {
			return nil, err
		}
	}
	return rules, nil
}

func (s *SettingService) SaveProjectRoleRules(ctx context.Context, rules []ProjectRoleRule) error {
	invalid := infraerrors.BadRequest("INVALID_PROJECT_RULE", "仅允许已知项目及 project_ 开头的普通角色，请检查匹配条件与期限")
	if len(rules) > 100 {
		return invalid
	}
	for i := range rules {
		r := &rules[i]
		r.Project = strings.ToLower(strings.TrimSpace(r.Project))
		r.Domain = strings.ToLower(strings.TrimSpace(r.Domain))
		r.Source = strings.ToLower(strings.TrimSpace(r.Source))
		r.Roles = normalizeBusinessRoles(r.Roles)
		if _, ok := registrationProjectRoles(r.Project); !ok || r.Project == "" || r.Days < 0 || r.Days > 36500 || len(r.Roles) == 0 || len(r.Roles) > 31 ||
			r.AttributeID < 0 || (r.AttributeID == 0) != (r.AttributeValue == "") || len(r.Domain) > 253 || strings.ContainsAny(r.Domain, "@ /") ||
			len(r.AttributeValue) > 512 || len(r.Source) > 32 {
			return invalid
		}
		for _, role := range r.Roles {
			if !strings.HasPrefix(role, "project_") || len(role) <= 8 || normalizeRegistrationProject(role) == "" {
				return invalid
			}
		}
	}
	sort.SliceStable(rules, func(i, j int) bool { return rules[i].Priority > rules[j].Priority })
	raw, err := json.Marshal(rules)
	if err != nil {
		return err
	}
	return s.settingRepo.Set(ctx, projectRoleRulesKey, string(raw))
}

// The base project role is independent of optional configured cohort roles.
// Public registration never accepts arbitrary attributes or role names.
func applyProjectRules(u *User, rules []ProjectRoleRule, attributes map[int64]string, verified bool, now time.Time) {
	_, domain, _ := strings.Cut(strings.ToLower(strings.TrimSpace(u.Email)), "@")
	for _, r := range rules {
		if u.RegistrationProject == "" || r.Project != u.RegistrationProject || (r.Source != "" && r.Source != u.SignupSource) ||
			(r.Domain != "" && (!verified || domain != r.Domain)) || (r.AttributeID > 0 && attributes[r.AttributeID] != r.AttributeValue) {
			continue
		}
		for _, role := range r.Roles {
			if !strings.HasPrefix(role, "project_") {
				continue
			}
			u.BusinessRoles = append(u.BusinessRoles, role)
			if r.Days > 0 {
				if u.BusinessRoleExpiries == nil {
					u.BusinessRoleExpiries = map[string]time.Time{}
				}
				u.BusinessRoleExpiries[role] = now.AddDate(0, 0, r.Days)
			} else {
				delete(u.BusinessRoleExpiries, role)
			}
		}
		u.BusinessRoles = normalizeBusinessRoles(u.BusinessRoles)
		return
	}
}
