package adminaccess

import "testing"

func TestScopedPermissionCatalogRequiresExplicitGrant(t *testing.T) {
	for _, id := range []string{"accounts.identity.read", "accounts.usage.read", "accounts.options.write", "accounts.rate.write", "groups.list.read", "groups.capacity.read", "openai.tokens.refresh"} {
		found := false
		for _, entry := range PermissionCatalog() {
			if entry.ID == id {
				found = true
			}
		}
		if !found {
			t.Errorf("权限未登记: %s", id)
		}
	}
	if RouteAllowed(Policy{}, "POST", "/api/v1/admin/openai/refresh-token") {
		t.Fatal("旧策略不得继承新增权限")
	}
}

func TestUserProvisioningPermissionsOnlyAllowDedicatedRoutes(t *testing.T) {
	create := Policy{GlobalPermissions: []string{"users.create"}}
	status := Policy{GlobalPermissions: []string{"users.status"}}
	both := Policy{GlobalPermissions: []string{"users.create", "users.status"}}
	cases := []struct {
		policy Policy
		method string
		path   string
		allow  bool
	}{
		{create, "POST", "/api/v1/admin/users/provision", true},
		{status, "PATCH", "/api/v1/admin/users/:id/provisioned-status", true},
		{create, "PATCH", "/api/v1/admin/users/:id/provisioned-status", false},
		{status, "POST", "/api/v1/admin/users/provision", false},
		{both, "POST", "/api/v1/admin/users", false},
		{both, "PUT", "/api/v1/admin/users/:id", false},
		{both, "POST", "/api/v1/admin/users/:id/balance", false},
		{both, "GET", "/api/v1/admin/users", false},
		{both, "DELETE", "/api/v1/admin/users/:id", false},
	}
	for _, tc := range cases {
		if got := RouteAllowed(tc.policy, tc.method, tc.path); got != tc.allow {
			t.Errorf("%s %s allowed=%t, want %t", tc.method, tc.path, got, tc.allow)
		}
	}
}
