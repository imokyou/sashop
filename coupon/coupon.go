package coupon

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Coupon struct {
	ID           string    `json:"id,omitempty"`
	Title        string    `json:"title,omitempty"`
	Code         string    `json:"code,omitempty"`
	Status       string    `json:"status,omitempty"`
	DiscountType string    `json:"discount_type,omitempty"`
	Value        string    `json:"value,omitempty"`
	StartsAt     string    `json:"starts_at,omitempty"`
	EndsAt       string    `json:"ends_at,omitempty"`
	UsageLimit   int       `json:"usage_limit,omitempty"`
	UsageCount   int       `json:"usage_count,omitempty"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
	UpdatedAt    time.Time `json:"updated_at,omitempty"`
}

type ListResponse struct {
	Coupons   []Coupon `json:"coupons"`
	Cursor    string   `json:"cursor"`
	PreCursor string   `json:"pre_cursor"`
}

func (s *Service) List(ctx context.Context, cursor string, pageSize int) (*ListResponse, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp ListResponse
	if err := s.Client.Get(ctx, s.Client.BuildPath("coupons"), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s *Service) Receive(ctx context.Context, customerID, couponID string) (*Coupon, error) {
	var resp struct {
		Coupon Coupon `json:"coupon"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("coupons/receive"), map[string]interface{}{"customer_id": customerID, "coupon_id": couponID}, &resp); err != nil {
		return nil, err
	}
	return &resp.Coupon, nil
}
