package memberroles

import (
	"app/actions"
	"app/handlers/members"
	"app/models"
	"app/services"
	"go.laravel.com/web"
)

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[struct {
		Role string `json:"role"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	return members.Result(actions.ChangeMemberRole(r, models.CurrentUser(r).ID, int64(id), input.Role, services.From(r).Demo.ProtectedEmails()))
}
