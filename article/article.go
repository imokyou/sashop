package article

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

// Service handles article-related API operations.
type Service struct{ Client *client.Client }

// Article represents a Shoplazza article.
type Article struct {
	ID             string    `json:"id,omitempty"`
	Title          string    `json:"title,omitempty"`
	Excerpt        string    `json:"excerpt,omitempty"`
	Content        string    `json:"content,omitempty"`
	Published      *bool     `json:"published,omitempty"`
	PublishedAt    string    `json:"published_at,omitempty"`
	Handle         string    `json:"handle,omitempty"`
	Author         string    `json:"author,omitempty"`
	SEOTitle       string    `json:"seo_title,omitempty"`
	SEODescription string    `json:"seo_description,omitempty"`
	SEOKeywords    []string  `json:"seo_keywords,omitempty"`
	BlogID         string    `json:"blog_id,omitempty"`
	Image          *Image    `json:"image,omitempty"`
	Tags           string    `json:"tags,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
}

// Image represents an image.
type Image struct {
	ID     string `json:"id,omitempty"`
	Src    string `json:"src,omitempty"`
	Alt    string `json:"alt,omitempty"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

// Author represents a blog article author.
type Author struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

// ListRequest contains parameters for listing articles.
type ListRequest struct {
	Cursor   string
	PageSize int
	Author   string
}

// ListResponse contains the response for listing articles.
type ListResponse struct {
	Articles  []Article `json:"articles"`
	Cursor    string    `json:"cursor"`
	PreCursor string    `json:"pre_cursor"`
}

func (s *Service) List(ctx context.Context, req *ListRequest) (*ListResponse, error) {
	path := s.Client.BuildPath("articles")
	params := url.Values{}
	if req != nil {
		if req.Cursor != "" {
			params.Set("cursor", req.Cursor)
		}
		if req.PageSize > 0 {
			params.Set("page_size", fmt.Sprintf("%d", req.PageSize))
		}
		if req.Author != "" {
			params.Set("author", req.Author)
		}
	}
	var resp ListResponse
	if err := s.Client.Get(ctx, path, params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, a *Article) (*Article, error) {
	var resp struct {
		Article Article `json:"article"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("articles"), map[string]interface{}{"article": a}, &resp); err != nil {
		return nil, err
	}
	return &resp.Article, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Article, error) {
	var resp struct {
		Article Article `json:"article"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("articles/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Article, nil
}

func (s *Service) Update(ctx context.Context, id string, a *Article) (*Article, error) {
	var resp struct {
		Article Article `json:"article"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("articles/%s", id)), map[string]interface{}{"article": a}, &resp); err != nil {
		return nil, err
	}
	return &resp.Article, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("articles/%s", id)), nil)
}

func (s *Service) Count(ctx context.Context) (int, error) {
	var resp struct {
		Count int `json:"count"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("articles/count"), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}

func (s *Service) ListAuthors(ctx context.Context) ([]Author, error) {
	var resp struct {
		Authors []Author `json:"authors"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("articles/authors"), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Authors, nil
}
