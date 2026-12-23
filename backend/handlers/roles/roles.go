package roles

import (
	"app/support/permissions"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	type role struct {
		Key                   string   `json:"key"`
		Name                  string   `json:"name"`
		Note                  string   `json:"note"`
		MemberCount           int64    `json:"member_count"`
		PurchaseApprovalLimit *int64   `json:"purchase_approval_limit,string"`
		Permissions           []string `json:"permissions"`
	}
	counts, err := db.Select[struct {
		Role  string
		Total int64
	}](r, "select inventory_role as role,count(*) as total from users where disabled_at is null group by inventory_role")
	if err != nil {
		return web.Fail(err)
	}
	members := map[string]int64{}
	for _, count := range counts {
		members[count.Role] = count.Total
	}
	rows := make([]role, len(permissions.Roles))
	for i, r := range permissions.Roles {
		rows[i] = role{r.Key, r.Name, r.Note, members[r.Key], r.PurchaseApprovalLimit, r.Permissions()}
	}
	return web.JSON(map[string]any{"data": rows}).WithHeader("Cache-Control", "no-store")
}
