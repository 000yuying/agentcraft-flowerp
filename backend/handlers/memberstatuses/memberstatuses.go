package memberstatuses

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
		Status string `json:"status"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	return members.Result(actions.ChangeMemberStatus(r, models.CurrentUser(r).ID, int64(id), input.Status, services.From(r).Demo.ProtectedEmails()))
}
