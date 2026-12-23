package actions

import (
	"context"
	"errors"
	"slices"
	"time"

	"app/support/permissions"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

var ErrMemberForbidden = errors.New("沒有調整成員的權限")
var ErrMemberNotFound = errors.New("找不到成員")
var ErrMemberInput = errors.New("職位或狀態不正確")
var ErrMemberSelf = errors.New("不能調整自己的職位或狀態")
var ErrMemberProtected = errors.New("公開示範帳號不可調整")
var ErrLastManager = errors.New("至少要保留一位可以管理成員的人")

const (
	MemberActive   = "active"
	MemberDisabled = "disabled"
)

type Member struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	RoleName string `json:"role_name" db:"-"`
	Status   string `json:"status"`
}

const memberSelect = "select id,name,email,inventory_role as role,case when disabled_at is null then 'active' else 'disabled' end as status from users"

func Members(ctx context.Context, role string, limit, offset int) ([]Member, int64, error) {
	where := " where (?='' or inventory_role=?)"
	total, err := db.SelectOne[struct{ Total int64 }](ctx, "select count(*) as total from users"+where, role, role)
	if err != nil {
		return nil, 0, err
	}
	members, err := db.Select[Member](ctx, memberSelect+where+" order by id limit ? offset ?", role, role, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	for i := range members {
		members[i].name()
	}
	return members, total.Total, nil
}

func (m *Member) name() {
	if role, ok := permissions.Find(m.Role); ok {
		m.RoleName = role.Name
	}
}

// ChangeMemberRole 調整成員職位；protected 是不可調整的帳號 Email（公開示範站使用）。
func ChangeMemberRole(ctx context.Context, actor, target int64, role string, protected []string) (Member, error) {
	if _, ok := permissions.Find(role); !ok {
		return Member{}, ErrMemberInput
	}
	keepsManager := permissions.Allows(role, permissions.Members, permissions.Edit)
	return changeMember(ctx, actor, target, protected, "role", role, keepsManager, func(m Member) string { return m.Role }, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update users set inventory_role=?,updated_at=? where id=?", role, date.Now(ctx), target)
		return err
	})
}

// ChangeMemberStatus 停用或恢復帳號；停用時一併撤銷所有登入，恢復後必須重新登入。
func ChangeMemberStatus(ctx context.Context, actor, target int64, status string, protected []string) (Member, error) {
	if status != MemberActive && status != MemberDisabled {
		return Member{}, ErrMemberInput
	}
	return changeMember(ctx, actor, target, protected, "status", status, status == MemberActive, func(m Member) string { return m.Status }, func(ctx context.Context) error {
		if status == MemberActive {
			_, err := db.Exec(ctx, "update users set disabled_at=null,updated_at=? where id=?", date.Now(ctx), target)
			return err
		}
		if _, err := db.Exec(ctx, "delete from api_tokens where user_id=?", target); err != nil {
			return err
		}
		_, err := db.Exec(ctx, "update users set disabled_at=?,updated_at=? where id=?", date.Now(ctx), date.Now(ctx), target)
		return err
	})
}

func changeMember(ctx context.Context, actor, target int64, protected []string, field, value string, keepsManager bool, current func(Member) string, apply func(context.Context) error) (Member, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (Member, error) {
		// 所有成員調整排成一列：兩位管理者同時互相降級或停用時，後到者會看到自己已失去權限。
		// 先鎖紀錄表再碰其他表，與示範重置的上鎖順序一致。
		if _, err := db.Exec(ctx, "lock table member_changes in share row exclusive mode"); err != nil {
			return Member{}, err
		}
		if err := requirePermission(ctx, actor, permissions.Members, permissions.Edit, ErrMemberForbidden); err != nil {
			return Member{}, err
		}
		// 鎖住帳號列再往下做：登入寫入 Token 前也鎖同一列，停用才不會漏刪同時建立的 Token。
		if _, err := db.Exec(ctx, "select id from users where id=? for update", target); err != nil {
			return Member{}, err
		}
		member, err := findMember(ctx, target)
		if err != nil {
			return Member{}, err
		}
		if !keepsManager {
			others, err := db.SelectOne[struct{ Count int64 }](ctx, "select count(*) as count from users where disabled_at is null and id<>? and inventory_role=any(?::text[])", target, permissions.Holders(permissions.Members, permissions.Edit))
			if err != nil {
				return Member{}, err
			}
			if others.Count == 0 {
				return Member{}, ErrLastManager
			}
		}
		if target == actor {
			return Member{}, ErrMemberSelf
		}
		if slices.Contains(protected, member.Email) {
			return Member{}, ErrMemberProtected
		}
		before := current(member)
		if before == value {
			return member, nil
		}
		if err := apply(ctx); err != nil {
			return Member{}, err
		}
		if _, err := db.Exec(ctx, "insert into member_changes(user_id,changed_by,field,before_value,after_value,created_at) values (?,?,?,?,?,?)", target, actor, field, before, value, date.Now(ctx)); err != nil {
			return Member{}, err
		}
		return findMember(ctx, target)
	})
}

func findMember(ctx context.Context, id int64) (Member, error) {
	members, err := db.Select[Member](ctx, memberSelect+" where id=?", id)
	if err != nil {
		return Member{}, err
	}
	if len(members) == 0 {
		return Member{}, ErrMemberNotFound
	}
	members[0].name()
	return members[0], nil
}
