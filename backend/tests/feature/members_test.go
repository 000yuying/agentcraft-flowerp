package feature_test

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"
	"time"

	"app/actions"
	"app/database/migrations"
	"app/models"
	"app/support/permissions"
	"app/tests"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
)

// loginToken 直接建立有效 Token，走真實 Bearer 驗證而不是 ActingAs。
func loginToken(t *testing.T, client *laraveltest.Client, user int64) string {
	t.Helper()
	token := rand.Text() + rand.Text()
	sum := sha256.Sum256([]byte(token))
	if _, err := db.Exec(client.Context(), "insert into api_tokens(token_hash,expires_at,user_id) values (?,?,?)", hex.EncodeToString(sum[:]), date.Now(client.Context()).Add(time.Hour), user); err != nil {
		t.Fatal(err)
	}
	return token
}

func memberPath(id int64, field string) string { return fmt.Sprintf("/api/members/%d/%s", id, field) }

func TestRoleChangeAffectsExistingLoginImmediately(t *testing.T) {
	client := tests.New(t)
	manager, member := roleUser(t, client, "manager"), roleUser(t, client, "viewer")
	admin := client.WithToken(loginToken(t, client, manager.ID))
	browser := client.WithToken(loginToken(t, client, member.ID)).WithHeader("Idempotency-Key", "role-change-key-001")

	browser.GetJSON("/api/session").AssertOK().AssertHeader("Cache-Control", "no-store").AssertJSONPath("data.user.role", "viewer").AssertJSONPath("data.user.role_name", "檢視者").AssertJSONMissingPath("data.user.email")
	browser.PostJSON("/api/receipt-orders", map[string]any{}).AssertStatus(403).AssertJSONPath("message", "receipt_forbidden")
	browser.GetJSON("/api/members").AssertStatus(403).AssertJSONPath("message", "permission_denied")

	admin.PutJSON(memberPath(member.ID, "role"), map[string]any{"role": "receiver"}).AssertOK().AssertJSONPath("data.role", "receiver").AssertJSONPath("data.role_name", "收貨員").AssertJSONMissingPath("data.password")
	browser.GetJSON("/api/session").AssertOK().AssertJSONPath("data.user.role", "receiver")
	browser.PostJSON("/api/receipt-orders", map[string]any{}).AssertStatus(422)
	browser.GetJSON("/api/dashboard").AssertStatus(403)

	admin.PutJSON(memberPath(member.ID, "role"), map[string]any{"role": "shipper"}).AssertOK()
	browser.PostJSON("/api/receipt-orders", map[string]any{}).AssertStatus(403)
	browser.GetJSON("/api/products").AssertStatus(403)

	// 重複送出相同職位視為成功，但不重複留紀錄。
	admin.PutJSON(memberPath(member.ID, "role"), map[string]any{"role": "shipper"}).AssertOK()
	client.AssertDatabaseCount("member_changes", 2)
	client.AssertDatabaseHas("member_changes", db.Values{"user_id": member.ID, "changed_by": manager.ID, "field": "role", "before_value": "viewer", "after_value": "receiver"})
	client.AssertDatabaseHas("member_changes", db.Values{"user_id": member.ID, "changed_by": manager.ID, "field": "role", "before_value": "receiver", "after_value": "shipper"})
}

func TestDisableRevokesLoginAndEnableRequiresNewLogin(t *testing.T) {
	client := tests.New(t)
	password := rand.Text()
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	manager, member := roleUser(t, client, "admin"), roleUser(t, client, "operator")
	if _, err := db.Exec(client.Context(), "update users set password=? where id=?", hashed, member.ID); err != nil {
		t.Fatal(err)
	}
	admin := client.WithToken(loginToken(t, client, manager.ID))
	token := loginToken(t, client, member.ID)
	login := map[string]any{"email": member.Email, "password": password}

	admin.PutJSON(memberPath(member.ID, "status"), map[string]any{"status": "disabled"}).AssertOK().AssertJSONPath("data.status", "disabled")
	client.WithToken(token).GetJSON("/api/products").AssertStatus(401)
	// 與密碼錯誤相同的回應，不透露帳號已停用。
	client.PostJSON("/api/session", login).AssertStatus(401).AssertJSONPath("message", "invalid_credentials")
	// 停用當下才發出的 Token 也不能用。
	late := loginToken(t, client, member.ID)
	client.WithToken(late).GetJSON("/api/products").AssertStatus(401)
	if _, err := actions.ReceiveStock(client.Context(), member.ID, 1, 1, "disabled-key-001"); !errors.Is(err, actions.ErrReceiptForbidden) {
		t.Fatalf("停用者的寫入應在交易內被拒絕：%v", err)
	}

	admin.PutJSON(memberPath(member.ID, "status"), map[string]any{"status": "active"}).AssertOK().AssertJSONPath("data.status", "active")
	client.WithToken(token).GetJSON("/api/products").AssertStatus(401)
	client.PostJSON("/api/session", login).AssertOK()
	client.AssertDatabaseHas("member_changes", db.Values{"user_id": member.ID, "field": "status", "before_value": "active", "after_value": "disabled"})
	client.AssertDatabaseHas("member_changes", db.Values{"user_id": member.ID, "field": "status", "before_value": "disabled", "after_value": "active"})
}

func TestMemberChangeRefusals(t *testing.T) {
	client := tests.New(t)
	manager := roleUser(t, client, "manager")
	browser := client.ActingAs(&manager)
	// 只剩一位管理者：不能降級或停用自己。
	browser.PutJSON(memberPath(manager.ID, "role"), map[string]any{"role": "viewer"}).AssertStatus(409).AssertJSONPath("message", "last_manager")
	browser.PutJSON(memberPath(manager.ID, "status"), map[string]any{"status": "disabled"}).AssertStatus(409).AssertJSONPath("message", "last_manager")
	// 停用中的管理者不算數。
	other := roleUser(t, client, "admin")
	if _, err := db.Exec(client.Context(), "update users set disabled_at=current_timestamp where id=?", other.ID); err != nil {
		t.Fatal(err)
	}
	browser.PutJSON(memberPath(manager.ID, "role"), map[string]any{"role": "viewer"}).AssertStatus(409)
	if _, err := db.Exec(client.Context(), "update users set disabled_at=null where id=?", other.ID); err != nil {
		t.Fatal(err)
	}
	// 還有其他管理者時，仍不能改自己（包含換成另一個管理職位）。
	for _, role := range []string{"admin", "viewer", "manager"} {
		browser.PutJSON(memberPath(manager.ID, "role"), map[string]any{"role": role}).AssertStatus(403).AssertJSONPath("message", "member_self_change")
	}
	browser.PutJSON(memberPath(manager.ID, "status"), map[string]any{"status": "disabled"}).AssertStatus(403)

	for _, input := range []map[string]any{{}, {"role": "root"}, {"role": ""}, {"role": "Manager"}} {
		browser.PutJSON(memberPath(other.ID, "role"), input).AssertStatus(422).AssertJSONPath("message", "invalid_member")
	}
	browser.PutJSON(memberPath(other.ID, "status"), map[string]any{"status": "deleted"}).AssertStatus(422)
	browser.PutJSON("/api/members/999999/role", map[string]any{"role": "viewer"}).AssertStatus(404).AssertJSONPath("message", "member_not_found")
	browser.PutJSON("/api/members/abc/role", map[string]any{"role": "viewer"}).AssertStatus(404)

	// 沒有權限的人不能調整任何人，也不能從 403／404 猜出成員是否存在。
	for _, role := range []string{"purchaser", "receiver", "picker", "shipper", "accountant", "operator", "viewer"} {
		user := roleUser(t, client, role)
		for _, target := range []int64{user.ID, other.ID, 999999} {
			client.ActingAs(&user).PutJSON(memberPath(target, "role"), map[string]any{"role": "manager"}).AssertStatus(403).AssertJSONPath("message", "permission_denied")
			client.ActingAs(&user).PutJSON(memberPath(target, "status"), map[string]any{"status": "disabled"}).AssertStatus(403)
		}
	}
	client.AssertDatabaseCount("member_changes", 0)
}

func TestMemberChangeRollsBackWhenRecordFails(t *testing.T) {
	client := tests.New(t)
	manager, member := roleUser(t, client, "manager"), roleUser(t, client, "viewer")
	if _, err := db.Exec(client.Context(), "alter table member_changes add constraint injected_failure check(after_value<>'picker')"); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ChangeMemberRole(client.Context(), manager.ID, member.ID, "picker", nil); err == nil {
		t.Fatal("紀錄寫入失敗時不應成功")
	}
	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "inventory_role": "viewer"})
}

func TestMemberAndRoleLists(t *testing.T) {
	client := tests.New(t)
	manager := roleUser(t, client, "manager")
	first, second := roleUser(t, client, "picker"), roleUser(t, client, "picker")
	browser := client.ActingAs(&manager)
	browser.GetJSON("/api/members?role=picker&limit=1&page=2").AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertJSONCount("data", 1).AssertJSONPath("data.0.id", second.ID).AssertJSONPath("data.0.role_name", "揀貨員").AssertJSONPath("data.0.status", "active").
		AssertJSONPath("pagination.total", 2).AssertJSONMissingPath("data.0.password").AssertJSONMissingPath("data.0.remember_token")
	browser.GetJSON("/api/members?role=accountant").AssertOK().AssertJSONCount("data", 0)
	for _, query := range []string{"role=root", "page=0", "page=1000001", "limit=101", "limit=abc"} {
		browser.GetJSON("/api/members?" + query).AssertStatus(422)
	}
	if _, err := actions.ChangeMemberStatus(client.Context(), manager.ID, first.ID, actions.MemberDisabled, nil); err != nil {
		t.Fatal(err)
	}
	browser.GetJSON("/api/roles").AssertOK().AssertJSONCount("data", len(permissions.Roles)).
		AssertJSONPath("data.0.key", "manager").AssertJSONPath("data.0.member_count", 1).AssertJSONPath("data.0.purchase_approval_limit", "100000").
		AssertJSONPath("data.1.key", "purchaser").AssertJSONPath("data.1.purchase_approval_limit", nil).
		AssertJSONPath("data.3.key", "picker").AssertJSONPath("data.3.member_count", 1)
}

func TestDemoModeProtectsSharedAccounts(t *testing.T) {
	password := rand.Text()
	t.Setenv("FLOWERP_DEMO_PASSWORD", password)
	client := tests.New(t, laraveltest.Env(map[string]string{"DATABASE_URL": demoDatabaseURL(t), "FLOWERP_DEMO_MODE": "true"}))
	client.Command("inventory:demo-reset").AssertSuccessful()
	// 重置後每個示範職位都能登入，看到的權限與定義一致；包含採購核准與盤點覆核。
	for index, role := range permissions.Roles {
		var token string
		visitor := client.WithIP(fmt.Sprintf("192.0.2.%d", index+1))
		visitor.PostJSON("/api/session", map[string]any{"email": role.Key + "@test.com", "password": password}).AssertOK().AssertJSONPathWhere("token", func(value string) bool { token = value; return true })
		visitor.WithToken(token).GetJSON("/api/session").AssertOK().AssertJSONPath("data.user.role", role.Key).AssertJSONCount("data.permissions", len(role.Permissions()))
	}
	find := func(email string) models.User {
		user, err := db.SelectOne[models.User](client.Context(), "select * from users where email=?", email)
		if err != nil {
			t.Fatal(err)
		}
		return user
	}
	manager, shared, visitor := find("manager@test.com"), find("operator@test.com"), roleUser(t, client, "viewer")
	browser := client.ActingAs(&manager)
	browser.PutJSON(memberPath(shared.ID, "role"), map[string]any{"role": "viewer"}).AssertStatus(403).AssertJSONPath("message", "demo_account_protected")
	browser.PutJSON(memberPath(shared.ID, "status"), map[string]any{"status": "disabled"}).AssertStatus(403).AssertJSONPath("message", "demo_account_protected")
	browser.PutJSON(memberPath(visitor.ID, "role"), map[string]any{"role": "picker"}).AssertOK()
}

// 模擬上一版資料庫：既有帳號的職位、登入與權限不變，也不會自動出現管理者。
func TestRoleMigrationKeepsExistingAccounts(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	for _, statement := range []string{
		"drop table member_changes", "alter table users drop column disabled_at",
		"alter table users drop constraint users_inventory_role_check",
		"alter table users add constraint users_inventory_role_check check (inventory_role in ('viewer','operator'))",
		"insert into users(id,name,email,password,inventory_role,created_at,updated_at) values (900001,'舊入庫員','old-operator@example.invalid','fixture-only','operator',current_timestamp,current_timestamp),(900002,'舊檢視者','old-viewer@example.invalid','fixture-only','viewer',current_timestamp,current_timestamp)",
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	operator, viewer := loginToken(t, client, 900001), loginToken(t, client, 900002)
	ran := false
	for _, migration := range migrations.All {
		if migration.Name == "2026_12_23_000039_add_roles_and_member_status" {
			if err := migration.Run(ctx); err != nil {
				t.Fatal(err)
			}
			ran = true
		}
	}
	if !ran {
		t.Fatal("找不到 migration")
	}
	for token, status := range map[string]int{operator: 422, viewer: 403} {
		browser := client.WithToken(token)
		for _, path := range []string{"products", "inventory-overview", "dashboard", "suppliers", "storage-locations", "receipt-orders"} {
			browser.GetJSON("/api/" + path).AssertOK()
		}
		browser.PostJSON("/api/receipts", map[string]any{}).AssertStatus(status)
		browser.GetJSON("/api/members").AssertStatus(403)
	}
	managers, err := db.SelectOne[struct{ Count int64 }](ctx, "select count(*) as count from users where inventory_role not in ('operator','viewer') or disabled_at is not null")
	if err != nil || managers.Count != 0 {
		t.Fatalf("升級不應改變職位或停用帳號：%+v %v", managers, err)
	}
}
