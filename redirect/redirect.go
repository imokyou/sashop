package redirect

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type URLRedirect struct {
	ID        string    `json:"id,omitempty"`
	Path      string    `json:"path,omitempty"`
	Target    string    `json:"target,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

type ListResponse struct {
	Redirects []URLRedirect `json:"redirects"`
	Cursor    string        `json:"cursor"`
	PreCursor string        `json:"pre_cursor"`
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
	if err := s.Client.Get(ctx, s.Client.BuildPath("redirects"), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, r *URLRedirect) (*URLRedirect, error) {
	var resp struct {
		Redirect URLRedirect `json:"redirect"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("redirects"), map[string]interface{}{"redirect": r}, &resp); err != nil {
		return nil, err
	}
	return &resp.Redirect, nil
}

func (s *Service) Get(ctx context.Context, id string) (*URLRedirect, error) {
	var resp struct {
		Redirect URLRedirect `json:"redirect"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("redirects/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Redirect, nil
}

func (s *Service) Update(ctx context.Context, id string, r *URLRedirect) (*URLRedirect, error) {
	var resp struct {
		Redirect URLRedirect `json:"redirect"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("redirects/%s", id)), map[string]interface{}{"redirect": r}, &resp); err != nil {
		return nil, err
	}
	return &resp.Redirect, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("redirects/%s", id)), nil)
}

func (s *Service) Search(ctx context.Context, keyword string) ([]URLRedirect, error) {
	params := url.Values{}
	if keyword != "" {
		params.Set("keyword", keyword)
	}
	var resp struct {
		Redirects []URLRedirect `json:"redirects"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("redirects/search"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Redirects, nil
}
