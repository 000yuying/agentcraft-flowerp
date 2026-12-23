package actions

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"app/support/inventory"
	"app/support/permissions"
	purchases "app/support/purchaseorders"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

var ErrPurchaseInput = errors.New("invalid_purchase_order")
var ErrPurchasePriceRequired = errors.New("unit_price_required")
var ErrPurchaseNotFound = errors.New("purchase_order_not_found")
var ErrPurchaseForbidden = errors.New("purchase_forbidden")
var ErrPurchaseNotCreator = errors.New("not_creator")
var ErrApprovalForbidden = errors.New("approval_forbidden")
var ErrSelfApproval = errors.New("self_approval")
var ErrApprovalLimit = errors.New("approval_limit_exceeded")
var ErrPurchaseKeyConflict = errors.New("idempotency_conflict")
var ErrPurchaseState = errors.New("state_conflict")

type PurchaseOrderInput struct {
	SupplierID   int64               `json:"supplier_id"`
	Urgent       bool                `json:"urgent"`
	ExpectedDate string              `json:"expected_date"`
	Note         string              `json:"note"`
	Lines        []PurchaseLineInput `json:"lines"`
}
type PurchaseLineInput struct {
	ProductID int64  `json:"product_id"`
	Quantity  int64  `json:"quantity"`
	UnitPrice *int64 `json:"unit_price"`
}
type PurchaseOrderUpdate struct {
	PurchaseOrderInput
	Revision int64 `json:"revision"`
}
type PurchaseDecision struct {
	Revision int64  `json:"revision"`
	Reason   string `json:"reason"`
	Comment  string `json:"comment"`
}

type PurchaseOrder struct {
	ID               int64           `json:"id"`
	Number           string          `json:"number"`
	SupplierID       int64           `json:"supplier_id"`
	SupplierName     string          `json:"supplier_name"`
	Status           string          `json:"status"`
	Urgent           bool            `json:"urgent"`
	ExpectedDate     string          `json:"expected_date"`
	Note             string          `json:"note"`
	Revision         int64           `json:"revision"`
	CreatedBy        int64           `json:"created_by"`
	CreatedByName    string          `json:"created_by_name"`
	CreatedAt        time.Time       `json:"created_at"`
	SubmittedAt      *time.Time      `json:"submitted_at"`
	DecidedBy        *int64          `json:"decided_by"`
	DecidedByName    *string         `json:"decided_by_name"`
	DecidedAt        *time.Time      `json:"decided_at"`
	RejectionReason  *string         `json:"rejection_reason"`
	RejectionComment string          `json:"rejection_comment"`
	LineCount        int64           `json:"line_count"`
	Subtotal         string          `json:"subtotal"`
	Tax              string          `json:"tax"`
	Total            string          `json:"total"`
	ApprovalReasons  []string        `json:"approval_reasons" db:"-"`
	Lines            []PurchaseLine  `json:"lines,omitempty" db:"-"`
	Events           []PurchaseEvent `json:"events,omitempty" db:"-"`
}
type PurchaseLine struct {
	ProductID    int64  `json:"product_id"`
	SKU          string `json:"sku"`
	Name         string `json:"name"`
	Quantity     int64  `json:"quantity,string"`
	UnitPrice    *int64 `json:"unit_price,string"`
	Amount       *int64 `json:"amount,string"`
	Stock        int64  `json:"stock,string"`
	ReorderLevel int64  `json:"reorder_level,string"`
	InTransit    string `json:"in_transit"`
}
type PurchaseEvent struct {
	Action    string    `json:"action"`
	UserID    int64     `json:"user_id"`
	UserName  string    `json:"user_name"`
	Reason    *string   `json:"reason"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

// 營業稅 5% 以元為單位四捨五入。
const PurchaseOrderSelect = `select o.id,o.number,o.supplier_id,s.name as supplier_name,o.status,o.urgent,coalesce(to_char(o.expected_date,'YYYY-MM-DD'),'') as expected_date,o.note,o.revision,o.created_by,c.name as created_by_name,o.created_at,o.submitted_at,o.decided_by,d.name as decided_by_name,o.decided_at,o.rejection_reason,o.rejection_comment,a.line_count,a.subtotal::text as subtotal,round(a.subtotal*0.05)::text as tax,(a.subtotal+round(a.subtotal*0.05))::text as total from purchase_orders o join suppliers s on s.id=o.supplier_id join users c on c.id=o.created_by left join users d on d.id=o.decided_by cross join lateral (select count(*) as line_count,coalesce(sum(quantity*unit_price),0) as subtotal from purchase_order_lines where order_id=o.id) a`

func (o *PurchaseOrder) FillApprovalReasons() error {
	total, err := strconv.ParseInt(o.Total, 10, 64)
	if err != nil {
		return fmt.Errorf("parse purchase order total: %w", err)
	}
	o.ApprovalReasons = purchases.ApprovalReasons(total, o.Urgent)
	return nil
}

func FindPurchaseOrder(ctx context.Context, id int64) (PurchaseOrder, error) {
	rows, err := db.Select[PurchaseOrder](ctx, PurchaseOrderSelect+" where o.id=?", id)
	if err != nil {
		return PurchaseOrder{}, err
	}
	if len(rows) == 0 {
		return PurchaseOrder{}, ErrPurchaseNotFound
	}
	order := rows[0]
	if err := order.FillApprovalReasons(); err != nil {
		return order, err
	}
	order.Lines, err = db.Select[PurchaseLine](ctx, `select l.product_id,p.sku,p.name,l.quantity,l.unit_price,l.quantity*l.unit_price as amount,p.stock,p.reorder_level,(select coalesce(sum(greatest(r.expected_quantity-coalesce(r.received_quantity,0),0)),0)::text from receipt_order_lines r join receipt_orders i on i.id=r.order_id where i.status='pending' and r.product_id=p.id) as in_transit from purchase_order_lines l join products p on p.id=l.product_id where l.order_id=? order by l.product_id`, id)
	if err != nil {
		return order, err
	}
	order.Events, err = db.Select[PurchaseEvent](ctx, "select e.action,e.user_id,u.name as user_name,e.reason,e.comment,e.created_at from purchase_order_events e join users u on u.id=e.user_id where e.order_id=? order by e.id", id)
	return order, err
}

func CreatePurchaseOrder(ctx context.Context, actor int64, key string, input PurchaseOrderInput) (PurchaseOrder, error) {
	return purchaseTransaction(ctx, func(ctx context.Context) (PurchaseOrder, error) {
		if err := requirePermission(ctx, actor, permissions.PurchaseOrders, permissions.Edit, ErrPurchaseForbidden); err != nil {
			return PurchaseOrder{}, err
		}
		if len(key) < 8 || len(key) > 128 || strings.TrimSpace(key) != key {
			return PurchaseOrder{}, ErrReceiptKey
		}
		if err := validatePurchaseInput(input); err != nil {
			return PurchaseOrder{}, err
		}
		encoded, err := json.Marshal(input)
		if err != nil {
			return PurchaseOrder{}, err
		}
		hash := fmt.Sprintf("%x", sha256.Sum256(encoded))
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?,0))", fmt.Sprintf("purchase:%d:%s", actor, key)); err != nil {
			return PurchaseOrder{}, err
		}
		prior, err := db.Select[struct {
			ID          int64
			RequestHash string
		}](ctx, "select id,request_hash from purchase_orders where created_by=? and idempotency_key=?", actor, key)
		if err != nil {
			return PurchaseOrder{}, err
		}
		if len(prior) > 0 {
			if prior[0].RequestHash != hash {
				return PurchaseOrder{}, ErrPurchaseKeyConflict
			}
			return FindPurchaseOrder(ctx, prior[0].ID)
		}
		if err := requirePurchaseReferences(ctx, input); err != nil {
			return PurchaseOrder{}, err
		}
		now := date.Now(ctx)
		row, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into purchase_orders(number,supplier_id,urgent,expected_date,note,created_by,created_at,idempotency_key,request_hash) values (?,?,?,nullif(?,'')::date,?,?,?,?,?) returning id", fmt.Sprintf("draft:%x", sha256.Sum224([]byte(fmt.Sprint(actor)+":"+key))), input.SupplierID, input.Urgent, input.ExpectedDate, input.Note, actor, now, key, hash)
		if err != nil {
			return PurchaseOrder{}, err
		}
		if _, err := db.Exec(ctx, "update purchase_orders set number=? where id=?", purchases.Number(now, row.ID), row.ID); err != nil {
			return PurchaseOrder{}, err
		}
		if err := insertPurchaseLines(ctx, row.ID, input.Lines); err != nil {
			return PurchaseOrder{}, err
		}
		if err := recordPurchaseEvent(ctx, row.ID, actor, "created", "", ""); err != nil {
			return PurchaseOrder{}, err
		}
		return FindPurchaseOrder(ctx, row.ID)
	})
}

func UpdatePurchaseOrder(ctx context.Context, actor, id int64, input PurchaseOrderUpdate) (PurchaseOrder, error) {
	return purchaseTransaction(ctx, func(ctx context.Context) (PurchaseOrder, error) {
		if err := requirePermission(ctx, actor, permissions.PurchaseOrders, permissions.Edit, ErrPurchaseForbidden); err != nil {
			return PurchaseOrder{}, err
		}
		if err := validatePurchaseInput(input.PurchaseOrderInput); err != nil {
			return PurchaseOrder{}, err
		}
		order, err := lockPurchaseOrder(ctx, id)
		if err != nil {
			return PurchaseOrder{}, err
		}
		if order.CreatedBy != actor {
			return PurchaseOrder{}, ErrPurchaseNotCreator
		}
		if !editablePurchase(order.Status) || order.Revision != input.Revision {
			return PurchaseOrder{}, ErrPurchaseState
		}
		if err := requirePurchaseReferences(ctx, input.PurchaseOrderInput); err != nil {
			return PurchaseOrder{}, err
		}
		if _, err := db.Exec(ctx, "update purchase_orders set supplier_id=?,urgent=?,expected_date=nullif(?,'')::date,note=?,revision=revision+1 where id=?", input.SupplierID, input.Urgent, input.ExpectedDate, input.Note, id); err != nil {
			return PurchaseOrder{}, err
		}
		if _, err := db.Exec(ctx, "delete from purchase_order_lines where order_id=?", id); err != nil {
			return PurchaseOrder{}, err
		}
		if err := insertPurchaseLines(ctx, id, input.Lines); err != nil {
			return PurchaseOrder{}, err
		}
		if err := recordPurchaseEvent(ctx, id, actor, "updated", "", ""); err != nil {
			return PurchaseOrder{}, err
		}
		return FindPurchaseOrder(ctx, id)
	})
}

func SubmitPurchaseOrder(ctx context.Context, actor, id, revision int64) (PurchaseOrder, error) {
	return purchaseTransaction(ctx, func(ctx context.Context) (PurchaseOrder, error) {
		if err := requirePermission(ctx, actor, permissions.PurchaseOrders, permissions.Edit, ErrPurchaseForbidden); err != nil {
			return PurchaseOrder{}, err
		}
		order, err := lockPurchaseOrder(ctx, id)
		if err != nil {
			return PurchaseOrder{}, err
		}
		if order.CreatedBy != actor {
			return PurchaseOrder{}, ErrPurchaseNotCreator
		}
		if order.Status == "pending_approval" && order.Revision == revision+1 {
			return FindPurchaseOrder(ctx, id)
		}
		if !editablePurchase(order.Status) || order.Revision != revision {
			return PurchaseOrder{}, ErrPurchaseState
		}
		unpriced, err := db.SelectOne[struct{ Count int64 }](ctx, "select count(*) as count from purchase_order_lines where order_id=? and unit_price is null", id)
		if err != nil {
			return PurchaseOrder{}, err
		}
		if unpriced.Count > 0 {
			return PurchaseOrder{}, ErrPurchasePriceRequired
		}
		if _, err := db.Exec(ctx, "update purchase_orders set status='pending_approval',revision=revision+1,submitted_at=?,decided_by=null,decided_at=null,rejection_reason=null,rejection_comment='' where id=?", date.Now(ctx), id); err != nil {
			return PurchaseOrder{}, err
		}
		if err := recordPurchaseEvent(ctx, id, actor, "submitted", "", ""); err != nil {
			return PurchaseOrder{}, err
		}
		return FindPurchaseOrder(ctx, id)
	})
}

func ApprovePurchaseOrder(ctx context.Context, actor, id, revision int64) (PurchaseOrder, error) {
	return decidePurchaseOrder(ctx, actor, id, "approved", PurchaseDecision{Revision: revision})
}

func RejectPurchaseOrder(ctx context.Context, actor, id int64, input PurchaseDecision) (PurchaseOrder, error) {
	if !purchases.ValidRejectionReason(input.Reason) || utf8.RuneCountInString(input.Comment) > 500 {
		return PurchaseOrder{}, ErrPurchaseInput
	}
	return decidePurchaseOrder(ctx, actor, id, "rejected", input)
}

func decidePurchaseOrder(ctx context.Context, actor, id int64, status string, input PurchaseDecision) (PurchaseOrder, error) {
	return purchaseTransaction(ctx, func(ctx context.Context) (PurchaseOrder, error) {
		approver, err := currentRole(ctx, actor)
		if err != nil {
			return PurchaseOrder{}, err
		}
		if !permissions.Allows(approver.Key, permissions.PurchaseOrders, permissions.Approve) || approver.PurchaseApprovalLimit == nil {
			return PurchaseOrder{}, ErrApprovalForbidden
		}
		locked, err := lockPurchaseOrder(ctx, id)
		if err != nil {
			return PurchaseOrder{}, err
		}
		if locked.CreatedBy == actor {
			return PurchaseOrder{}, ErrSelfApproval
		}
		order, err := FindPurchaseOrder(ctx, id)
		if err != nil {
			return PurchaseOrder{}, err
		}
		if order.Revision != input.Revision {
			return PurchaseOrder{}, ErrPurchaseState
		}
		if order.Status == status && order.DecidedBy != nil && *order.DecidedBy == actor {
			if status == "rejected" && (*order.RejectionReason != input.Reason || order.RejectionComment != input.Comment) {
				return PurchaseOrder{}, ErrPurchaseState
			}
			return order, nil
		}
		if order.Status != "pending_approval" {
			return PurchaseOrder{}, ErrPurchaseState
		}
		if status == "approved" {
			total, err := strconv.ParseInt(order.Total, 10, 64)
			if err != nil {
				return PurchaseOrder{}, fmt.Errorf("parse purchase order total: %w", err)
			}
			if total > *approver.PurchaseApprovalLimit {
				return PurchaseOrder{}, ErrApprovalLimit
			}
		}
		if _, err := db.Exec(ctx, "update purchase_orders set status=?,decided_by=?,decided_at=?,rejection_reason=nullif(?,''),rejection_comment=? where id=?", status, actor, date.Now(ctx), input.Reason, input.Comment, id); err != nil {
			return PurchaseOrder{}, err
		}
		if err := recordPurchaseEvent(ctx, id, actor, status, input.Reason, input.Comment); err != nil {
			return PurchaseOrder{}, err
		}
		return FindPurchaseOrder(ctx, id)
	})
}

func purchaseTransaction(ctx context.Context, run func(context.Context) (PurchaseOrder, error)) (PurchaseOrder, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, run)
}

type lockedPurchase struct {
	Status    string
	Revision  int64
	CreatedBy int64
}

func lockPurchaseOrder(ctx context.Context, id int64) (lockedPurchase, error) {
	rows, err := db.Select[lockedPurchase](ctx, "select status,revision,created_by from purchase_orders where id=? for update", id)
	if err != nil {
		return lockedPurchase{}, err
	}
	if len(rows) == 0 {
		return lockedPurchase{}, ErrPurchaseNotFound
	}
	return rows[0], nil
}

func editablePurchase(status string) bool { return status == "draft" || status == "rejected" }

// validatePurchaseInput 同時依商品 id 排序品項，讓相同內容得到相同的重送雜湊。
func validatePurchaseInput(input PurchaseOrderInput) error {
	if input.SupplierID < 1 || utf8.RuneCountInString(input.Note) > 500 || len(input.Lines) < 1 || len(input.Lines) > purchases.MaxLines {
		return ErrPurchaseInput
	}
	if input.ExpectedDate != "" {
		parsed, err := time.Parse("2006-01-02", input.ExpectedDate)
		if err != nil || parsed.Year() < 1 {
			return ErrPurchaseInput
		}
	}
	sort.Slice(input.Lines, func(i, j int) bool { return input.Lines[i].ProductID < input.Lines[j].ProductID })
	for i, line := range input.Lines {
		if line.ProductID < 1 || line.Quantity < 1 || line.Quantity > inventory.MaxReceiptQuantity || (i > 0 && input.Lines[i-1].ProductID == line.ProductID) {
			return ErrPurchaseInput
		}
		if line.UnitPrice != nil && (*line.UnitPrice < 1 || *line.UnitPrice > purchases.MaxUnitPrice) {
			return ErrPurchaseInput
		}
	}
	return nil
}

func requirePurchaseReferences(ctx context.Context, input PurchaseOrderInput) error {
	supplier, err := db.Select[struct{ ID int64 }](ctx, "select id from suppliers where id=?", input.SupplierID)
	if err != nil {
		return err
	}
	if len(supplier) == 0 {
		return ErrPurchaseNotFound
	}
	for _, line := range input.Lines {
		product, err := db.Select[struct{ ID int64 }](ctx, "select id from products where id=?", line.ProductID)
		if err != nil {
			return err
		}
		if len(product) == 0 {
			return ErrPurchaseNotFound
		}
	}
	return nil
}

func insertPurchaseLines(ctx context.Context, id int64, lines []PurchaseLineInput) error {
	for _, line := range lines {
		if _, err := db.Exec(ctx, "insert into purchase_order_lines(order_id,product_id,quantity,unit_price) values (?,?,?,?)", id, line.ProductID, line.Quantity, line.UnitPrice); err != nil {
			return err
		}
	}
	return nil
}

func recordPurchaseEvent(ctx context.Context, order, actor int64, action, reason, comment string) error {
	_, err := db.Exec(ctx, "insert into purchase_order_events(order_id,user_id,action,reason,comment,created_at) values (?,?,?,nullif(?,''),?,?)", order, actor, action, reason, comment, date.Now(ctx))
	return err
}
