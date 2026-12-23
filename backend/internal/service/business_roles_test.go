package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type roleTestGroups struct {
	GroupRepository
	getByID *Group
}

func (r *roleTestGroups) Create(ctx context.Context, g *Group) error { g.ID = 4; return nil }
func (r *roleTestGroups) GetByID(ctx context.Context, id int64) (*Group, error) {
	return r.getByID, nil
}
func (r *roleTestGroups) Update(ctx context.Context, g *Group) error { return nil }

func TestGroupConcurrencyAdminRoundTrip(t *testing.T) {
	ctx := context.Background()
	repo := &roleTestGroups{}
	admin := &adminServiceImpl{groupRepo: repo}
	g, err := admin.CreateGroup(ctx, &CreateGroupInput{Name: "test", RateMultiplier: 1, BusinessRoles: []string{" VIP ", "vip"}})
	require.NoError(t, err)
	require.True(t, g.IsExclusive)
	require.Equal(t, []string{"vip"}, g.BusinessRoles)
	require.Zero(t, g.UserConcurrencyLimit)
	repo.getByID = g
	for _, limit := range []int{1, 2, 0, -1} {
		updated, err := admin.UpdateGroup(ctx, g.ID, &UpdateGroupInput{UserConcurrencyLimit: &limit})
		if limit < 0 {
			require.Error(t, err)
			continue
		}
		require.NoError(t, err)
		require.Equal(t, limit, updated.UserConcurrencyLimit)
		updated, err = admin.UpdateGroup(ctx, g.ID, &UpdateGroupInput{Name: "edited"})
		require.NoError(t, err)
		require.Equal(t, limit, updated.UserConcurrencyLimit)
	}
}

func TestGroupRoleExpiryAndAuthSnapshot(t *testing.T) {
	past := time.Now().Add(-time.Minute)
	u := &User{ID: 2, Concurrency: 7, BusinessRoles: []string{"one", "vip"}, BusinessRoleExpiries: map[string]time.Time{"one": past}}
	g := &Group{ID: 5, IsExclusive: true, UserConcurrencyLimit: 1, BusinessRoles: []string{"one", "vip"}, FreeGroup: true}
	svc := &APIKeyService{}
	entry := svc.snapshotFromAPIKey(context.Background(), &APIKey{ID: 6, User: u, UserID: u.ID, Group: g, GroupID: &g.ID})
	key := svc.snapshotToAPIKey("test", entry)
	require.Equal(t, 7, key.User.Concurrency)
	require.Equal(t, 1, key.Group.UserConcurrencyLimit)
	require.True(t, key.User.CanUseStandardGroup(key.Group))
	require.True(t, key.Group.IsFreeGroup())
	key.User.BusinessRoleExpiries["vip"] = past
	require.False(t, key.User.CanUseStandardGroup(key.Group))
	key.User.AllowedGroups = []int64{g.ID}
	require.True(t, key.User.CanUseStandardGroup(key.Group))
	key.User.GroupGrantExpiries = map[int64]time.Time{g.ID: past}
	require.False(t, key.User.CanUseStandardGroup(key.Group))
	key.User.BusinessRoles = []string{"new"}
	key.Group.BusinessRoles = []string{"new"}
	require.True(t, key.User.CanUseStandardGroup(key.Group))
	key.Group.SubscriptionType = SubscriptionTypeSubscription
	require.False(t, key.User.CanUseStandardGroup(key.Group))
}

func TestProjectRulesAndFreeGroup(t *testing.T) {
	for _, bad := range []string{"vip", "free", "admin", "student", "unknown"} {
		_, ok := registrationProjectRoles(bad)
		require.False(t, ok)
	}
	now := time.Now()
	u := &User{RegistrationProject: "zerowallscience", SignupSource: "email", Email: "demo@university.test", BusinessRoles: []string{"zerowallscience"}}
	rules := []ProjectRoleRule{
		{Project: u.RegistrationProject, Domain: "university.test", AttributeID: 4, AttributeValue: "ok", Roles: []string{"project_school"}, Days: 2},
		{Project: u.RegistrationProject, Roles: []string{"project_general", "vip"}},
	}
	applyProjectRules(u, rules, map[int64]string{4: "ok"}, false, now)
	require.Equal(t, []string{"project_general", "zerowallscience"}, u.BusinessRoles)
	u.BusinessRoles = []string{"zerowallscience"}
	applyProjectRules(u, rules, map[int64]string{4: "ok"}, true, now)
	require.Equal(t, []string{"project_school", "zerowallscience"}, u.ActiveBusinessRoles(now))
	require.Equal(t, []string{"zerowallscience"}, u.ActiveBusinessRoles(now.AddDate(0, 0, 2)))
	g := &Group{BusinessRoles: u.BusinessRoles, FreeGroup: true}
	require.Error(t, validateGroupGrants(g))
	g.BusinessRoles = []string{"vip"}
	require.NoError(t, validateGroupGrants(g))
	require.True(t, g.IsExclusive)
	text, image := computePeakAwareMultipliers(&APIKey{Group: g}, 1, now)
	require.Zero(t, text)
	require.Zero(t, image)
}
