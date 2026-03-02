package webhook

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Webhook struct {
	ID        string    `json:"id,omitempty"`
	Topic     string    `json:"topic,omitempty"`
	Address   string    `json:"address,omitempty"`
	Format    string    `json:"format,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

func (s *Service) List(ctx context.Context, cursor string, pageSize int) ([]Webhook, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Webhooks []Webhook `json:"webhooks"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("webhooks"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Webhooks, nil
}

func (s *Service) Create(ctx context.Context, wh *Webhook) (*Webhook, error) {
	var resp struct {
		Webhook Webhook `json:"webhook"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("webhooks"), map[string]interface{}{"webhook": wh}, &resp); err != nil {
		return nil, err
	}
	return &resp.Webhook, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Webhook, error) {
	var resp struct {
		Webhook Webhook `json:"webhook"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("webhooks/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Webhook, nil
}

func (s *Service) Update(ctx context.Context, id string, wh *Webhook) (*Webhook, error) {
	var resp struct {
		Webhook Webhook `json:"webhook"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("webhooks/%s", id)), map[string]interface{}{"webhook": wh}, &resp); err != nil {
		return nil, err
	}
	return &resp.Webhook, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("webhooks/%s", id)), nil)
}

func (s *Service) Count(ctx context.Context) (int, error) {
	var resp struct {
		Count int `json:"count"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("webhooks/count"), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}
