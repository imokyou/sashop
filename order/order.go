package order

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Order struct {
	ID                string     `json:"id,omitempty"`
	Name              string     `json:"name,omitempty"`
	OrderNumber       string     `json:"order_number,omitempty"`
	Email             string     `json:"email,omitempty"`
	Phone             string     `json:"phone,omitempty"`
	TotalPrice        string     `json:"total_price,omitempty"`
	SubtotalPrice     string     `json:"subtotal_price,omitempty"`
	TotalTax          string     `json:"total_tax,omitempty"`
	TotalDiscount     string     `json:"total_discount,omitempty"`
	Currency          string     `json:"currency,omitempty"`
	FinancialStatus   string     `json:"financial_status,omitempty"`
	FulfillmentStatus string     `json:"fulfillment_status,omitempty"`
	CustomerID        string     `json:"customer_id,omitempty"`
	LineItems         []LineItem `json:"line_items,omitempty"`
	Note              string     `json:"note,omitempty"`
	Tags              string     `json:"tags,omitempty"`
	CancelReason      string     `json:"cancel_reason,omitempty"`
	CancelledAt       string     `json:"cancelled_at,omitempty"`
	Gateway           string     `json:"gateway,omitempty"`
	CreatedAt         time.Time  `json:"created_at,omitempty"`
	UpdatedAt         time.Time  `json:"updated_at,omitempty"`
}

type LineItem struct {
	ID           string `json:"id,omitempty"`
	ProductID    string `json:"product_id,omitempty"`
	VariantID    string `json:"variant_id,omitempty"`
	Title        string `json:"title,omitempty"`
	VariantTitle string `json:"variant_title,omitempty"`
	SKU          string `json:"sku,omitempty"`
	Quantity     int    `json:"quantity,omitempty"`
	Price        string `json:"price,omitempty"`
}

type Risk struct {
	ID             string `json:"id,omitempty"`
	OrderID        string `json:"order_id,omitempty"`
	Message        string `json:"message,omitempty"`
	Score          string `json:"score,omitempty"`
	Recommendation string `json:"recommendation,omitempty"`
	Source         string `json:"source,omitempty"`
	CauseCancel    *bool  `json:"cause_cancel,omitempty"`
	Display        *bool  `json:"display,omitempty"`
}

type Transaction struct {
	ID        string    `json:"id,omitempty"`
	OrderID   string    `json:"order_id,omitempty"`
	Amount    string    `json:"amount,omitempty"`
	Currency  string    `json:"currency,omitempty"`
	Kind      string    `json:"kind,omitempty"`
	Status    string    `json:"status,omitempty"`
	Gateway   string    `json:"gateway,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type Refund struct {
	ID        string    `json:"id,omitempty"`
	OrderID   string    `json:"order_id,omitempty"`
	Amount    string    `json:"amount,omitempty"`
	Currency  string    `json:"currency,omitempty"`
	Note      string    `json:"note,omitempty"`
	Status    string    `json:"status,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type PostSaleOrder struct {
	ID        string    `json:"id,omitempty"`
	OrderID   string    `json:"order_id,omitempty"`
	Status    string    `json:"status,omitempty"`
	Type      string    `json:"type,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type PaymentChannel struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
	Provider string `json:"provider,omitempty"`
	Active   *bool  `json:"active,omitempty"`
}

type ListRequest struct {
	Cursor            string
	PageSize          int
	Status            string
	FinancialStatus   string
	FulfillmentStatus string
	CreatedAtMin      string
	CreatedAtMax      string
}

type ListResponse struct {
	Orders    []Order `json:"orders"`
	Cursor    string  `json:"cursor"`
	PreCursor string  `json:"pre_cursor"`
}

// --- Order CRUD ---

func (s *Service) List(ctx context.Context, req *ListRequest) (*ListResponse, error) {
	params := url.Values{}
	if req != nil {
		if req.Cursor != "" {
			params.Set("cursor", req.Cursor)
		}
		if req.PageSize > 0 {
			params.Set("page_size", fmt.Sprintf("%d", req.PageSize))
		}
		if req.Status != "" {
			params.Set("status", req.Status)
		}
		if req.FinancialStatus != "" {
			params.Set("financial_status", req.FinancialStatus)
		}
		if req.FulfillmentStatus != "" {
			params.Set("fulfillment_status", req.FulfillmentStatus)
		}
		if req.CreatedAtMin != "" {
			params.Set("created_at_min", req.CreatedAtMin)
		}
		if req.CreatedAtMax != "" {
			params.Set("created_at_max", req.CreatedAtMax)
		}
	}
	var resp ListResponse
	if err := s.Client.Get(ctx, s.Client.BuildPath("orders"), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, o *Order) (*Order, error) {
	var resp struct {
		Order Order `json:"order"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("orders"), map[string]interface{}{"order": o}, &resp); err != nil {
		return nil, err
	}
	return &resp.Order, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Order, error) {
	var resp struct {
		Order Order `json:"order"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Order, nil
}

func (s *Service) Update(ctx context.Context, id string, o *Order) (*Order, error) {
	var resp struct {
		Order Order `json:"order"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s", id)), map[string]interface{}{"order": o}, &resp); err != nil {
		return nil, err
	}
	return &resp.Order, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s", id)), nil)
}

func (s *Service) Cancel(ctx context.Context, id, reason string) (*Order, error) {
	var resp struct {
		Order Order `json:"order"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/cancel", id)), map[string]interface{}{"reason": reason}, &resp); err != nil {
		return nil, err
	}
	return &resp.Order, nil
}

func (s *Service) GetByNumber(ctx context.Context, number string) (*Order, error) {
	var resp struct {
		Order Order `json:"order"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("orders/number/%s", number)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Order, nil
}

func (s *Service) Count(ctx context.Context) (int, error) {
	var resp struct {
		Count int `json:"count"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("orders/count"), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}

func (s *Service) PaySuccess(ctx context.Context, id string) (*Order, error) {
	var resp struct {
		Order Order `json:"order"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/pay_success", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Order, nil
}

// --- Risks ---

func (s *Service) ListRisks(ctx context.Context, orderID string) ([]Risk, error) {
	var resp struct {
		Risks []Risk `json:"risks"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/risks", orderID)), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Risks, nil
}

func (s *Service) CreateRisk(ctx context.Context, orderID string, r *Risk) (*Risk, error) {
	var resp struct {
		Risk Risk `json:"risk"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/risks", orderID)), map[string]interface{}{"risk": r}, &resp); err != nil {
		return nil, err
	}
	return &resp.Risk, nil
}

func (s *Service) DeleteRisk(ctx context.Context, orderID, riskID string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/risks/%s", orderID, riskID)), nil)
}

// --- Transactions ---

func (s *Service) ListTransactions(ctx context.Context, orderID string) ([]Transaction, error) {
	var resp struct {
		Transactions []Transaction `json:"transactions"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/transactions", orderID)), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Transactions, nil
}

// --- Refunds ---

func (s *Service) ListRefunds(ctx context.Context, orderID string) ([]Refund, error) {
	var resp struct {
		Refunds []Refund `json:"refund_records"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/refund_records", orderID)), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Refunds, nil
}

func (s *Service) CreateRefund(ctx context.Context, orderID string, r *Refund) (*Refund, error) {
	var resp struct {
		Refund Refund `json:"refund"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/refund_records", orderID)), map[string]interface{}{"refund": r}, &resp); err != nil {
		return nil, err
	}
	return &resp.Refund, nil
}

func (s *Service) RefundCount(ctx context.Context) (int, error) {
	var resp struct {
		Count int `json:"count"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("refund_records/count"), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}

// --- Post-Sale Orders ---

func (s *Service) ListPostSaleOrders(ctx context.Context, cursor string, pageSize int) ([]PostSaleOrder, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		PostSaleOrders []PostSaleOrder `json:"post_sale_orders"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("post_sale_orders"), params, &resp); err != nil {
		return nil, err
	}
	return resp.PostSaleOrders, nil
}

func (s *Service) DeletePostSaleOrder(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("post_sale_orders/%s", id)), nil)
}

// --- Payment Channels ---

func (s *Service) ListPaymentChannels(ctx context.Context) ([]PaymentChannel, error) {
	var resp struct {
		PaymentChannels []PaymentChannel `json:"payment_channels"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("payment_channels"), nil, &resp); err != nil {
		return nil, err
	}
	return resp.PaymentChannels, nil
}
