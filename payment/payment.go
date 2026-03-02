package payment

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type PaymentOrder struct {
	ID        string    `json:"id,omitempty"`
	OrderID   string    `json:"order_id,omitempty"`
	Amount    string    `json:"amount,omitempty"`
	Currency  string    `json:"currency,omitempty"`
	Status    string    `json:"status,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type Dispute struct {
	ID        string    `json:"id,omitempty"`
	OrderID   string    `json:"order_id,omitempty"`
	Amount    string    `json:"amount,omitempty"`
	Currency  string    `json:"currency,omitempty"`
	Status    string    `json:"status,omitempty"`
	Reason    string    `json:"reason,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type Settlement struct {
	ID        string    `json:"id,omitempty"`
	Amount    string    `json:"amount,omitempty"`
	Currency  string    `json:"currency,omitempty"`
	Status    string    `json:"status,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

func (s *Service) ListPaymentOrders(ctx context.Context, cursor string, pageSize int) ([]PaymentOrder, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		PaymentOrders []PaymentOrder `json:"payment_orders"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("payment_orders"), params, &resp); err != nil {
		return nil, err
	}
	return resp.PaymentOrders, nil
}

func (s *Service) GetPaymentOrder(ctx context.Context, id string) (*PaymentOrder, error) {
	var resp struct {
		PaymentOrder PaymentOrder `json:"payment_order"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("payment_orders/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.PaymentOrder, nil
}

func (s *Service) ListDisputes(ctx context.Context, cursor string, pageSize int) ([]Dispute, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Disputes []Dispute `json:"disputes"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("disputes"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Disputes, nil
}

func (s *Service) ListSettlements(ctx context.Context, cursor string, pageSize int) ([]Settlement, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Settlements []Settlement `json:"settlements"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("settlements"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Settlements, nil
}

func (s *Service) ListPayouts(ctx context.Context, cursor string, pageSize int) ([]map[string]interface{}, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Payouts []map[string]interface{} `json:"payouts"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("payouts"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Payouts, nil
}
