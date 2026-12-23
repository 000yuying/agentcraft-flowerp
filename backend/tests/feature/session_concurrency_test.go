package feature_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"app/actions"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

type loginRace struct {
	client          *laraveltest.Client
	ctx             context.Context
	manager, member int64
	input           map[string]any
}

// loginRaceFixture 使用真實的多條連線；與 TestLastManagersCannotRemoveEachOther 同一個閘門。
func loginRaceFixture(t *testing.T) loginRace {
	t.Helper()
	target := os.Getenv("ERP_CONCURRENCY_DATABASE_URL")
	if target == "" {
		t.Skip("需獨立真實 PostgreSQL：ERP_CONCURRENCY_DATABASE_URL")
	}
	address, err := url.Parse(target)
	if err != nil || (address.Hostname() != "127.0.0.1" && address.Hostname() != "localhost") || !strings.HasSuffix(address.Path, "_concurrency") {
		t.Fatal("只允許本機 _concurrency 驗收資料庫")
	}
	client := offlineClient(t, map[string]string{"DATABASE_URL": target})
	ctx, cancel := context.WithTimeout(client.Context(), 30*time.Second)
	t.Cleanup(cancel)
	password := rand.Text()
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		t.Fatal(err)
	}
	race := loginRace{client: client, ctx: ctx}
	stamp := time.Now().UnixNano()
	email := fmt.Sprintf("login-member-%d@example.invalid", stamp)
	for _, user := range []struct {
		id          *int64
		email, role string
	}{{&race.manager, fmt.Sprintf("login-manager-%d@example.invalid", stamp), "manager"}, {&race.member, email, "operator"}} {
		row, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into users(name,email,password,inventory_role,created_at,updated_at) values ('登入併發驗收',?,?,?,current_timestamp,current_timestamp) returning id", user.email, hashed, user.role)
		if err != nil {
			t.Fatal(err)
		}
		*user.id = row.ID
	}
	race.input = map[string]any{"email": email, "password": password}
	t.Cleanup(func() {
		// 測試結束時 ctx 已取消，清理要用不受取消影響的 context。
		ctx := context.WithoutCancel(ctx)
		if _, err := db.Exec(ctx, "delete from member_changes where user_id=?", race.member); err != nil {
			t.Error(err)
		}
		if _, err := db.Exec(ctx, "delete from users where id in (?,?)", race.manager, race.member); err != nil {
			t.Error(err)
		}
	})
	return race
}

func (r loginRace) login() <-chan *webtest.Response {
	done := make(chan *webtest.Response, 1)
	go func() { done <- r.client.PostJSON("/api/session", r.input) }()
	return done
}

func (r loginRace) setStatus(ctx context.Context, status string) error {
	_, err := actions.ChangeMemberStatus(ctx, r.manager, r.member, status, nil)
	return err
}

// waitForLock 等到指定數量的連線卡在鎖上；finished 先成立時提早返回 false。
func (r loginRace) waitForLock(t *testing.T, want int64, finished func() bool) bool {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		waiting, err := db.SelectOne[struct{ Count int64 }](r.ctx, "select count(distinct pid) as count from pg_locks where not granted and pid in (select pid from pg_stat_activity where datname=current_database())")
		if err != nil {
			t.Fatal(err)
		}
		if waiting.Count >= want {
			return true
		}
		if finished() {
			return false
		}
	}
	t.Fatalf("等不到 %d 條連線進入等待", want)
	return false
}

func (r loginRace) tokens(t *testing.T) int64 {
	t.Helper()
	row, err := db.SelectOne[struct{ Count int64 }](r.ctx, "select count(*) as count from api_tokens where user_id=?", r.member)
	if err != nil {
		t.Fatal(err)
	}
	return row.Count
}

// 登入已通過檢查、正要寫入 Token 時帳號被停用：恢復帳號後，那個 Token 不可以再使用。
func TestDisableRevokesTokenFromInFlightLogin(t *testing.T) {
	race := loginRaceFixture(t)
	name := fmt.Sprintf("pause_login_%d", race.member)
	for _, query := range []string{
		fmt.Sprintf("create function %s() returns trigger language plpgsql as $$ begin perform pg_advisory_xact_lock(%d); return new; end $$", name, race.member),
		fmt.Sprintf("create trigger %s before insert on api_tokens for each row when (new.user_id=%d) execute function %s()", name, race.member, name),
	} {
		if _, err := db.Exec(race.ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	defer db.Exec(race.ctx, fmt.Sprintf("drop function if exists %s() cascade", name))

	var login <-chan *webtest.Response
	disabled := make(chan error, 1)
	if err := db.Transaction(race.ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(?)", race.member); err != nil {
			return err
		}
		login = race.login()
		if !race.waitForLock(t, 1, func() bool { return len(login) == 1 }) {
			t.Fatal("登入沒有等待就結束了")
		}
		go func() { disabled <- race.setStatus(race.ctx, actions.MemberDisabled) }()
		// 停用要嘛等登入結束，要嘛已經做完；兩種情況都放行登入，再看留下什麼。
		race.waitForLock(t, 2, func() bool { return len(disabled) == 1 })
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	response := <-login
	if err := <-disabled; err != nil {
		t.Fatal(err)
	}
	if left := race.tokens(t); left != 0 {
		t.Errorf("停用後不應留下 Token，實際 %d 個", left)
	}
	if err := race.setStatus(race.ctx, actions.MemberActive); err != nil {
		t.Fatal(err)
	}
	var token string
	response.AssertOK().AssertJSONPathWhere("token", func(value string) bool { token = value; return len(value) == 64 })
	race.client.WithToken(token).GetJSON("/api/session").AssertStatus(401)
	race.client.PostJSON("/api/session", race.input).AssertOK()
}

// 停用先鎖住帳號、尚未提交時登入：登入要等結果，並得到與密碼錯誤相同的回應。
func TestLoginWaitsForDisableInProgress(t *testing.T) {
	race := loginRaceFixture(t)
	var login <-chan *webtest.Response
	if err := db.Transaction(race.ctx, func(ctx context.Context) error {
		if err := race.setStatus(ctx, actions.MemberDisabled); err != nil {
			return err
		}
		login = race.login()
		race.waitForLock(t, 1, func() bool { return len(login) == 1 })
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	response := <-login
	response.AssertStatus(401)
	wrong := race.client.PostJSON("/api/session", map[string]any{"email": race.input["email"], "password": rand.Text()}).AssertStatus(401)
	if string(response.Body) != string(wrong.Body) {
		t.Errorf("停用與密碼錯誤的回應應相同：%s／%s", response.Body, wrong.Body)
	}
	if left := race.tokens(t); left != 0 {
		t.Errorf("被拒絕的登入不應留下 Token，實際 %d 個", left)
	}
}

// 示範重置依序鎖 api_tokens、users；登入等待 api_tokens 時不可以已經握有 users 的鎖，否則兩邊互等。
func TestLoginKeepsDemoResetLockOrder(t *testing.T) {
	race := loginRaceFixture(t)
	var login <-chan *webtest.Response
	release := errors.New("結束模擬重置")
	err := db.Transaction(race.ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "lock table api_tokens in exclusive mode"); err != nil {
			return err
		}
		login = race.login()
		if !race.waitForLock(t, 1, func() bool { return len(login) == 1 }) {
			t.Fatal("登入沒有等待就結束了")
		}
		if _, err := db.Exec(ctx, "lock table users in exclusive mode nowait"); err != nil {
			return fmt.Errorf("登入等待期間不應握有 users 的鎖：%w", err)
		}
		return release
	})
	if !errors.Is(err, release) {
		t.Fatal(err)
	}
	(<-login).AssertOK()
}
