package actions

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"app/support/permissions"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

var ErrSupplierNotFound = errors.New("supplier_not_found")
var ErrSupplierProductNotFound = errors.New("product_not_found")
var ErrSupplierForbidden = errors.New("supplier_forbidden")
var ErrSupplierKey = errors.New("invalid_idempotency_key")
var ErrSupplierKeyConflict = errors.New("idempotency_conflict")
var ErrSupplierState = errors.New("state_conflict")

var SupplierPaymentTerms = []string{"net_30", "net_45", "cod", "prepaid"}
var SupplierStatuses = []string{"active", "watch", "inactive"}

const maxSupplierProducts = 100

// SupplierFieldError 是可指回單一欄位的輸入錯誤。
type SupplierFieldError struct{ Field, Message string }

func (e *SupplierFieldError) Error() string { return e.Message }

type SupplierInput struct {
	Name         string                 `json:"name"`
	TaxID        string                 `json:"tax_id"`
	ContactName  string                 `json:"contact_name"`
	Phone        string                 `json:"phone"`
	PaymentTerms string                 `json:"payment_terms"`
	Category     string                 `json:"category"`
	MinOrderNote string                 `json:"min_order_note"`
	Status       string                 `json:"status"`
	Products     []SupplierProductInput `json:"products"`
}
type SupplierProductInput struct {
	ProductID int64  `json:"product_id"`
	UnitPrice int64  `json:"unit_price"`
	LeadDays  *int64 `json:"lead_days"`
}
type SupplierUpdate struct {
	SupplierInput
	Revision int64 `json:"revision"`
}
type Supplier struct {
	ID           int64   `json:"id"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	TaxID        *string `json:"tax_id"`
	ContactName  string  `json:"contact_name"`
	Phone        string  `json:"phone"`
	PaymentTerms *string `json:"payment_terms"`
	Category     string  `json:"category"`
	MinOrderNote string  `json:"min_order_note"`
	Status       string  `json:"status"`
	Revision     int64   `json:"revision"`
}
type SupplierDetail struct {
	Supplier
	Products []SupplierProduct `json:"products"`
}
type SupplierProduct struct {
	ProductID int64  `json:"product_id"`
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	UnitPrice int64  `json:"unit_price,string"`
	LeadDays  int64  `json:"lead_days"`
}

const SupplierSelect = `select s.id,s.code,s.name,s.tax_id,s.contact_name,s.phone,s.payment_terms,s.category,s.min_order_note,s.status,s.revision from suppliers s`

func FindSupplier(ctx context.Context, id int64) (SupplierDetail, error) {
	rows, err := db.Select[Supplier](ctx, SupplierSelect+" where s.id=?", id)
	if err != nil {
		return SupplierDetail{}, err
	}
	if len(rows) == 0 {
		return SupplierDetail{}, ErrSupplierNotFound
	}
	products, err := db.Select[SupplierProduct](ctx, "select l.product_id,p.sku,p.name,l.unit_price,l.lead_days from supplier_products l join products p on p.id=l.product_id where l.supplier_id=? order by l.product_id", id)
	return SupplierDetail{Supplier: rows[0], Products: products}, err
}

func CreateSupplier(ctx context.Context, actor int64, key string, input SupplierInput) (SupplierDetail, error) {
	return supplierTransaction(ctx, actor, func(ctx context.Context) (SupplierDetail, error) {
		if len(key) < 8 || len(key) > 128 || strings.TrimSpace(key) != key {
			return SupplierDetail{}, ErrSupplierKey
		}
		if input.Status == "" {
			input.Status = "active"
		}
		if err := validateSupplier(input); err != nil {
			return SupplierDetail{}, err
		}
		encoded, err := json.Marshal(input)
		if err != nil {
			return SupplierDetail{}, err
		}
		hash := fmt.Sprintf("%x", sha256.Sum256(encoded))
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?,0))", fmt.Sprintf("supplier:%d:%s", actor, key)); err != nil {
			return SupplierDetail{}, err
		}
		prior, err := db.Select[struct {
			ID          int64
			RequestHash string
		}](ctx, "select id,request_hash from suppliers where created_by=? and idempotency_key=?", actor, key)
		if err != nil {
			return SupplierDetail{}, err
		}
		if len(prior) > 0 {
			if prior[0].RequestHash != hash {
				return SupplierDetail{}, ErrSupplierKeyConflict
			}
			return FindSupplier(ctx, prior[0].ID)
		}
		now := date.Now(ctx)
		row, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into suppliers(code,name,tax_id,contact_name,phone,payment_terms,category,min_order_note,status,created_by,idempotency_key,request_hash,created_at,updated_at) values (?,?,?,?,?,?,?,?,?,?,?,?,?,?) returning id", fmt.Sprintf("draft:%x", sha256.Sum224([]byte(fmt.Sprint(actor)+":"+key))), input.Name, input.TaxID, input.ContactName, input.Phone, input.PaymentTerms, input.Category, input.MinOrderNote, input.Status, actor, key, hash, now, now)
		if err != nil {
			return SupplierDetail{}, err
		}
		if _, err := db.Exec(ctx, "update suppliers set code=? where id=?", fmt.Sprintf("SUP-%04d", row.ID), row.ID); err != nil {
			return SupplierDetail{}, err
		}
		if err := insertSupplierProducts(ctx, row.ID, input.Products); err != nil {
			return SupplierDetail{}, err
		}
		return FindSupplier(ctx, row.ID)
	})
}

// UpdateSupplier 整筆覆寫資料與供應品項。
func UpdateSupplier(ctx context.Context, actor, id int64, input SupplierUpdate) (SupplierDetail, error) {
	return supplierTransaction(ctx, actor, func(ctx context.Context) (SupplierDetail, error) {
		if err := validateSupplier(input.SupplierInput); err != nil {
			return SupplierDetail{}, err
		}
		// 漏傳 products 不可視為清空品項。
		if input.Products == nil {
			return SupplierDetail{}, &SupplierFieldError{"products", "請提供供應品項清單；沒有品項時傳空陣列"}
		}
		rows, err := db.Select[struct{ Revision int64 }](ctx, "select revision from suppliers where id=? for update", id)
		if err != nil {
			return SupplierDetail{}, err
		}
		if len(rows) == 0 {
			return SupplierDetail{}, ErrSupplierNotFound
		}
		if rows[0].Revision != input.Revision {
			return SupplierDetail{}, ErrSupplierState
		}
		if _, err := db.Exec(ctx, "update suppliers set name=?,tax_id=?,contact_name=?,phone=?,payment_terms=?,category=?,min_order_note=?,status=?,revision=revision+1,updated_at=? where id=?", input.Name, input.TaxID, input.ContactName, input.Phone, input.PaymentTerms, input.Category, input.MinOrderNote, input.Status, date.Now(ctx), id); err != nil {
			return SupplierDetail{}, err
		}
		if _, err := db.Exec(ctx, "delete from supplier_products where supplier_id=?", id); err != nil {
			return SupplierDetail{}, err
		}
		if err := insertSupplierProducts(ctx, id, input.Products); err != nil {
			return SupplierDetail{}, err
		}
		return FindSupplier(ctx, id)
	})
}

func supplierTransaction(ctx context.Context, actor int64, run func(context.Context) (SupplierDetail, error)) (SupplierDetail, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (SupplierDetail, error) {
		if err := requirePermission(ctx, actor, permissions.Suppliers, permissions.Edit, ErrSupplierForbidden); err != nil {
			return SupplierDetail{}, err
		}
		return run(ctx)
	})
}

// validateSupplier 同時依商品 id 排序品項，讓相同內容得到相同的重送雜湊。
func validateSupplier(input SupplierInput) error {
	length := utf8.RuneCountInString
	switch {
	case input.Name == "" || length(input.Name) > 255:
		return &SupplierFieldError{"name", "供應商名稱必填，最多 255 字"}
	case len(input.TaxID) != 8 || strings.Trim(input.TaxID, "0123456789") != "":
		return &SupplierFieldError{"tax_id", "統一編號必須是 8 位數字"}
	case input.Phone == "" || length(input.Phone) > 32:
		return &SupplierFieldError{"phone", "聯絡電話必填，最多 32 字"}
	case !slices.Contains(SupplierPaymentTerms, input.PaymentTerms):
		return &SupplierFieldError{"payment_terms", "請選擇付款條件"}
	case length(input.ContactName) > 64:
		return &SupplierFieldError{"contact_name", "聯絡人最多 64 字"}
	case length(input.Category) > 100:
		return &SupplierFieldError{"category", "供應類別最多 100 字"}
	case length(input.MinOrderNote) > 100:
		return &SupplierFieldError{"min_order_note", "最低訂購說明最多 100 字"}
	case !slices.Contains(SupplierStatuses, input.Status):
		return &SupplierFieldError{"status", "請選擇合作狀態"}
	case len(input.Products) > maxSupplierProducts:
		return &SupplierFieldError{"products", "供應品項最多 100 筆"}
	}
	sort.Slice(input.Products, func(i, j int) bool { return input.Products[i].ProductID < input.Products[j].ProductID })
	for i, p := range input.Products {
		if p.ProductID < 1 || p.UnitPrice < 1 || p.UnitPrice > 10_000_000 || p.LeadDays == nil || *p.LeadDays < 0 || *p.LeadDays > 365 || (i > 0 && input.Products[i-1].ProductID == p.ProductID) {
			return &SupplierFieldError{"products", "品項不可重複，進價須為 1 至 10,000,000 元，交期須為 0 至 365 天"}
		}
	}
	return nil
}

func insertSupplierProducts(ctx context.Context, supplier int64, products []SupplierProductInput) error {
	for _, p := range products {
		found, err := db.Select[struct{ ID int64 }](ctx, "select id from products where id=?", p.ProductID)
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return ErrSupplierProductNotFound
		}
		if _, err := db.Exec(ctx, "insert into supplier_products(supplier_id,product_id,unit_price,lead_days) values (?,?,?,?)", supplier, p.ProductID, p.UnitPrice, *p.LeadDays); err != nil {
			return err
		}
	}
	return nil
}
