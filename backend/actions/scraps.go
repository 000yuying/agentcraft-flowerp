package actions

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"app/support/scraps"
	"go.laravel.com/db"
)

var ErrScrapForbidden = errors.New("使用者沒有報廢權限")
var ErrScrapConflict = errors.New("冪等鍵已用於不同報廢內容")
var ErrScrapKey = errors.New("冪等鍵長度必須為 8～128 個字元")
var ErrScrapInput = errors.New("請檢查報廢商品、數量、原因與備註")
var ErrScrapInsufficient = errors.New("報廢數量超過目前庫存")
var ErrScrapNotFound = errors.New("找不到報廢單或商品")

type ScrapInput struct {
	ProductID int64  `json:"product_id"`
	Quantity  int64  `json:"quantity"`
	Reason    string `json:"reason"`
	Note      string `json:"note"`
}

type Scrap struct {
	ID          int64     `json:"id"`
	Number      string    `json:"number"`
	UserID      int64     `json:"user_id"`
	ProductID   int64     `json:"product_id"`
	ProductSKU  string    `json:"product_sku"`
	ProductName string    `json:"product_name"`
	Quantity    int64     `json:"quantity"`
	Reason      string    `json:"reason"`
	Note        string    `json:"note"`
	StockAfter  int64     `json:"stock_after,string"`
	CreatedAt   time.Time `json:"created_at"`
}

// ScrapSelect 的單號不足六位才補零；lpad 會截斷較長的字串，長度須取六與實際位數的較大值。
const ScrapSelect = "select s.id,'SC-'||lpad(s.id::text,greatest(6,length(s.id::text)),'0') as number,s.user_id,s.product_id,p.sku as product_sku,p.name as product_name,s.quantity,s.reason,s.note,s.stock_after,s.created_at from stock_scraps s join products p on p.id=s.product_id"

// RegisterScrap 在同一交易內扣庫存並寫報廢單。扣庫存時機（登記當下）待本人確認。
func RegisterScrap(ctx context.Context, actor int64, key string, in ScrapInput) (Scrap, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if len(key) < 8 || len(key) > 128 || strings.TrimSpace(key) != key {
		return Scrap{}, ErrScrapKey
	}
	in.Note = strings.TrimSpace(in.Note)
	if in.ProductID < 1 || in.Quantity < 1 || in.Quantity > scraps.MaxQuantity || !scraps.ValidReason(in.Reason) || utf8.RuneCountInString(in.Note) > scraps.MaxNoteRunes {
		return Scrap{}, ErrScrapInput
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (Scrap, error) {
		user, err := db.SelectOne[struct{ Role string }](ctx, "select inventory_role as role from users where id = ?", actor)
		if err != nil {
			return Scrap{}, err
		}
		if user.Role != "operator" {
			return Scrap{}, ErrScrapForbidden
		}
		if _, err = db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?, 0))", "scrap:"+key+":"+strconv.FormatInt(actor, 10)); err != nil {
			return Scrap{}, err
		}
		previous, err := db.Select[Scrap](ctx, ScrapSelect+" where s.user_id = ? and s.idempotency_key = ?", actor, key)
		if err != nil {
			return Scrap{}, err
		}
		if len(previous) > 0 {
			p := previous[0]
			if p.ProductID != in.ProductID || p.Quantity != in.Quantity || p.Reason != in.Reason || p.Note != in.Note {
				return Scrap{}, ErrScrapConflict
			}
			return p, nil
		}
		items, err := db.Select[struct{ Stock int64 }](ctx, "select stock from products where id = ? for update", in.ProductID)
		if err != nil {
			return Scrap{}, err
		}
		if len(items) == 0 {
			return Scrap{}, ErrScrapNotFound
		}
		if items[0].Stock < in.Quantity {
			return Scrap{}, ErrScrapInsufficient
		}
		stock := items[0].Stock - in.Quantity
		if _, err = db.Exec(ctx, "update products set stock = ?, updated_at = current_timestamp where id = ?", stock, in.ProductID); err != nil {
			return Scrap{}, err
		}
		created, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into stock_scraps (user_id,product_id,quantity,reason,note,stock_after,idempotency_key) values (?,?,?,?,?,?,?) returning id", actor, in.ProductID, in.Quantity, in.Reason, in.Note, stock, key)
		if err != nil {
			return Scrap{}, err
		}
		return db.SelectOne[Scrap](ctx, ScrapSelect+" where s.id = ?", created.ID)
	})
}

func FindScrap(ctx context.Context, id int64) (Scrap, error) {
	rows, err := db.Select[Scrap](ctx, ScrapSelect+" where s.id = ?", id)
	if err != nil {
		return Scrap{}, err
	}
	if len(rows) == 0 {
		return Scrap{}, ErrScrapNotFound
	}
	return rows[0], nil
}
