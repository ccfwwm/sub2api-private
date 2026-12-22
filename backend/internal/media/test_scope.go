package media

import (
	"context"
	"slices"
)

type adminTestKey struct{}
type adminTestScope struct {
	Account  int64
	Template string
}

func WithAdminTest(ctx context.Context, account int64, template string) context.Context {
	return context.WithValue(ctx, adminTestKey{}, adminTestScope{Account: account, Template: template})
}
func testScope(ctx context.Context) adminTestScope {
	scope, _ := ctx.Value(adminTestKey{}).(adminTestScope)
	return scope
}
func filterTestCaps(ctx context.Context, caps []Capability) []Capability {
	scope := testScope(ctx)
	if scope == (adminTestScope{}) {
		return caps
	}
	selected := make([]Capability, 0, len(caps))
	for _, cap := range caps {
		if scope.Template != "" && (cap.Template == nil || cap.Template.ID != scope.Template || cap.Template.Status != "enabled") {
			continue
		}
		if scope.Account != 0 {
			if !slices.Contains(cap.AccountIDs, scope.Account) {
				continue
			}
			cap.AccountIDs = []int64{scope.Account}
		}
		selected = append(selected, cap)
	}
	return selected
}
