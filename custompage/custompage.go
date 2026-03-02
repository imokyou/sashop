package custompage

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Page struct {
	ID             string    `json:"id,omitempty"`
	Title          string    `json:"title,omitempty"`
	Handle         string    `json:"handle,omitempty"`
	BodyHTML       string    `json:"body_html,omitempty"`
	Published      *bool     `json:"published,omitempty"`
	PublishedAt    string    `json:"published_at,omitempty"`
	SEOTitle       string    `json:"seo_title,omitempty"`
	SEODescription string    `json:"seo_description,omitempty"`
	SEOKeywords    []string  `json:"seo_keywords,omitempty"`
	TemplateSuffix string    `json:"template_suffix,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
}

type ListResponse struct {
	Pages     []Page `json:"pages"`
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
	if err := s.Client.Get(ctx, s.Client.BuildPath("pages"), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, p *Page) (*Page, error) {
	var resp struct {
		Page Page `json:"page"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("pages"), map[string]interface{}{"page": p}, &resp); err != nil {
		return nil, err
	}
	return &resp.Page, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Page, error) {
	var resp struct {
		Page Page `json:"page"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("pages/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Page, nil
}

func (s *Service) Update(ctx context.Context, id string, p *Page) (*Page, error) {
	var resp struct {
		Page Page `json:"page"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("pages/%s", id)), map[string]interface{}{"page": p}, &resp); err != nil {
		return nil, err
	}
	return &resp.Page, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("pages/%s", id)), nil)
}

func (s *Service) Count(ctx context.Context) (int, error) {
	var resp struct {
		Count int `json:"count"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("pages/count"), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}

func (s *Service) Search(ctx context.Context, keyword string) ([]Page, error) {
	params := url.Values{}
	if keyword != "" {
		params.Set("keyword", keyword)
	}
	var resp struct {
		Pages []Page `json:"pages"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("pages/search"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Pages, nil
}

func (s *Service) BatchDelete(ctx context.Context, ids []string) error {
	return s.Client.DeleteWithBody(ctx, s.Client.BuildPath("pages/batch"), map[string]interface{}{"ids": ids}, nil)
}

func (s *Service) BatchGet(ctx context.Context, ids []string) ([]Page, error) {
	var resp struct {
		Pages []Page `json:"pages"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("pages/batch"), map[string]interface{}{"ids": ids}, &resp); err != nil {
		return nil, err
	}
	return resp.Pages, nil
}
