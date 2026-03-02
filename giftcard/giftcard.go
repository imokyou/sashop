package giftcard

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type GiftCard struct {
	ID           string    `json:"id,omitempty"`
	Code         string    `json:"code,omitempty"`
	InitialValue string    `json:"initial_value,omitempty"`
	Balance      string    `json:"balance,omitempty"`
	Currency     string    `json:"currency,omitempty"`
	Status       string    `json:"status,omitempty"`
	Note         string    `json:"note,omitempty"`
	ExpiresOn    string    `json:"expires_on,omitempty"`
	CustomerID   string    `json:"customer_id,omitempty"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
}

func (s *Service) List(ctx context.Context, cursor string, pageSize int) ([]GiftCard, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		GiftCards []GiftCard `json:"gift_cards"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("gift_cards"), params, &resp); err != nil {
		return nil, err
	}
	return resp.GiftCards, nil
}

func (s *Service) Create(ctx context.Context, gc *GiftCard) (*GiftCard, error) {
	var resp struct {
		GiftCard GiftCard `json:"gift_card"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("gift_cards"), map[string]interface{}{"gift_card": gc}, &resp); err != nil {
		return nil, err
	}
	return &resp.GiftCard, nil
}

func (s *Service) Get(ctx context.Context, id string) (*GiftCard, error) {
	var resp struct {
		GiftCard GiftCard `json:"gift_card"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("gift_cards/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.GiftCard, nil
}

func (s *Service) Update(ctx context.Context, id string, gc *GiftCard) (*GiftCard, error) {
	var resp struct {
		GiftCard GiftCard `json:"gift_card"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("gift_cards/%s", id)), map[string]interface{}{"gift_card": gc}, &resp); err != nil {
		return nil, err
	}
	return &resp.GiftCard, nil
}

func (s *Service) Disable(ctx context.Context, id string) (*GiftCard, error) {
	var resp struct {
		GiftCard GiftCard `json:"gift_card"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("gift_cards/%s/disable", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.GiftCard, nil
}

func (s *Service) BatchCreate(ctx context.Context, gcs []GiftCard) ([]GiftCard, error) {
	var resp struct {
		GiftCards []GiftCard `json:"gift_cards"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("gift_cards/batch"), map[string]interface{}{"gift_cards": gcs}, &resp); err != nil {
		return nil, err
	}
	return resp.GiftCards, nil
}
