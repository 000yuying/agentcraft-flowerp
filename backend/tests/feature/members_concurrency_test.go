package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"app/actions"
	"go.laravel.com/db"
)

// 兩位僅有的管理者同時降級或停用對方：每一輪都只能成功一個，不能兩個都失去權限。
func TestLastManagersCannotRemoveEachOther(t *testing.T) {
	target := os.Getenv("ERP_CONCURRENCY_DATABASE_URL")
	if target == "" {
		t.Skip("需獨立真實 PostgreSQL：ERP_CONCURRENCY_DATABASE_URL")
	}
	address, err := url.Parse(target)
	if err != nil || (address.Hostname() != "127.0.0.1" && address.Hostname() != "localhost") || !strings.HasSuffix(address.Path, "_concurrency") {
		t.Fatal("只允許本機 _concurrency 驗收資料庫")
	}
	// 不使用 RefreshDatabase：要讓兩條真實連線看到彼此已提交的結果。
	client := offlineClient(t, map[string]string{"DATABASE_URL": target})
	ctx, cancel := context.WithTimeout(client.Context(), 30*time.Second)
	defer cancel()
	var managers [2]int64
	for i := range managers {
		row, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into users(name,email,password,inventory_role) values ('併發管理者',?,'fixture-only','manager') returning id", fmt.Sprintf("manager-%d-%d@example.invalid", i, time.Now().UnixNano()))
		if err != nil {
			t.Fatal(err)
		}
		managers[i] = row.ID
	}
	defer func() {
		db.Exec(ctx, "delete from member_changes where user_id in (?,?)", managers[0], managers[1])
		db.Exec(ctx, "delete from users where id in (?,?)", managers[0], managers[1])
	}()
	for round := range 20 {
		if _, err := db.Exec(ctx, "update users set inventory_role='manager',disabled_at=null where id in (?,?)", managers[0], managers[1]); err != nil {
			t.Fatal(err)
		}
		start := make(chan struct{})
		results := make(chan error, 2)
		for i := range managers {
			go func() {
				<-start
				var err error
				if (round+i)%2 == 0 {
					_, err = actions.ChangeMemberRole(ctx, managers[i], managers[1-i], "viewer", nil)
				} else {
					_, err = actions.ChangeMemberStatus(ctx, managers[i], managers[1-i], actions.MemberDisabled, nil)
				}
				results <- err
			}()
		}
		close(start)
		succeeded := 0
		for range managers {
			switch err := <-results; {
			case err == nil:
				succeeded++
			case !errors.Is(err, actions.ErrMemberForbidden):
				t.Fatalf("第 %d 輪出現非預期錯誤：%v", round, err)
			}
		}
		left, err := db.SelectOne[struct{ Count int64 }](ctx, "select count(*) as count from users where id in (?,?) and inventory_role='manager' and disabled_at is null", managers[0], managers[1])
		if err != nil || succeeded != 1 || left.Count != 1 {
			t.Fatalf("第 %d 輪：成功 %d 個、剩餘管理者 %d 位，兩者都應為 1（%v）", round, succeeded, left.Count, err)
		}
	}
}
