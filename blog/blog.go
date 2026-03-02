package blog

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Blog struct {
	ID             string    `json:"id,omitempty"`
	Title          string    `json:"title,omitempty"`
	Handle         string    `json:"handle,omitempty"`
	Commentable    string    `json:"commentable,omitempty"`
	SEOTitle       string    `json:"seo_title,omitempty"`
	SEODescription string    `json:"seo_description,omitempty"`
	SEOKeywords    []string  `json:"seo_keywords,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
}

type ListResponse struct {
	Blogs     []Blog `json:"blogs"`
	Cursor    string `json:"cursor"`
	PreCursor string `json:"pre_cursor"`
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
	if err := s.Client.Get(ctx, s.Client.BuildPath("blogs"), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, b *Blog) (*Blog, error) {
	var resp struct {
		Blog Blog `json:"blog"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("blogs"), map[string]interface{}{"blog": b}, &resp); err != nil {
		return nil, err
	}
	return &resp.Blog, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Blog, error) {
	var resp struct {
		Blog Blog `json:"blog"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("blogs/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Blog, nil
}

func (s *Service) Update(ctx context.Context, id string, b *Blog) (*Blog, error) {
	var resp struct {
		Blog Blog `json:"blog"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("blogs/%s", id)), map[string]interface{}{"blog": b}, &resp); err != nil {
		return nil, err
	}
	return &resp.Blog, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("blogs/%s", id)), nil)
}

func (s *Service) Count(ctx context.Context) (int, error) {
	var resp struct {
		Count int `json:"count"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("blogs/count"), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}
