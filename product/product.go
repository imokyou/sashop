package product

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Product struct {
	ID             string    `json:"id,omitempty"`
	Title          string    `json:"title,omitempty"`
	BodyHTML       string    `json:"body_html,omitempty"`
	Vendor         string    `json:"vendor,omitempty"`
	ProductType    string    `json:"product_type,omitempty"`
	Handle         string    `json:"handle,omitempty"`
	Status         string    `json:"status,omitempty"`
	Published      *bool     `json:"published,omitempty"`
	PublishedAt    string    `json:"published_at,omitempty"`
	Tags           string    `json:"tags,omitempty"`
	Variants       []Variant `json:"variants,omitempty"`
	Images         []Image   `json:"images,omitempty"`
	Options        []Option  `json:"options,omitempty"`
	SEOTitle       string    `json:"seo_title,omitempty"`
	SEODescription string    `json:"seo_description,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
}

type Variant struct {
	ID                string    `json:"id,omitempty"`
	ProductID         string    `json:"product_id,omitempty"`
	Title             string    `json:"title,omitempty"`
	Price             string    `json:"price,omitempty"`
	CompareAtPrice    string    `json:"compare_at_price,omitempty"`
	SKU               string    `json:"sku,omitempty"`
	Barcode           string    `json:"barcode,omitempty"`
	Position          int       `json:"position,omitempty"`
	Weight            string    `json:"weight,omitempty"`
	WeightUnit        string    `json:"weight_unit,omitempty"`
	InventoryItemID   string    `json:"inventory_item_id,omitempty"`
	InventoryQuantity int       `json:"inventory_quantity,omitempty"`
	Option1           string    `json:"option1,omitempty"`
	Option2           string    `json:"option2,omitempty"`
	Option3           string    `json:"option3,omitempty"`
	RequiresShipping  *bool     `json:"requires_shipping,omitempty"`
	CreatedAt         time.Time `json:"created_at,omitempty"`
	UpdatedAt         time.Time `json:"updated_at,omitempty"`
}

type Image struct {
	ID       string `json:"id,omitempty"`
	Src      string `json:"src,omitempty"`
	Alt      string `json:"alt,omitempty"`
	Position int    `json:"position,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
}

type Option struct {
	ID       string   `json:"id,omitempty"`
	Name     string   `json:"name,omitempty"`
	Position int      `json:"position,omitempty"`
	Values   []string `json:"values,omitempty"`
}

type Category struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
	ParentID string `json:"parent_id,omitempty"`
	Level    int    `json:"level,omitempty"`
}

type Collection struct {
	ID             string    `json:"id,omitempty"`
	Title          string    `json:"title,omitempty"`
	Handle         string    `json:"handle,omitempty"`
	BodyHTML       string    `json:"body_html,omitempty"`
	Published      *bool     `json:"published,omitempty"`
	SortOrder      string    `json:"sort_order,omitempty"`
	SEOTitle       string    `json:"seo_title,omitempty"`
	SEODescription string    `json:"seo_description,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
}

type Collect struct {
	ID           string    `json:"id,omitempty"`
	ProductID    string    `json:"product_id,omitempty"`
	CollectionID string    `json:"collection_id,omitempty"`
	Position     int       `json:"position,omitempty"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
}

type Comment struct {
	ID        string   `json:"id,omitempty"`
	ProductID string   `json:"product_id,omitempty"`
	Author    string   `json:"author,omitempty"`
	Email     string   `json:"email,omitempty"`
	Content   string   `json:"content,omitempty"`
	Rating    int      `json:"rating,omitempty"`
	Status    string   `json:"status,omitempty"`
	Images    []string `json:"images,omitempty"`
}

type ListRequest struct {
	Cursor   string
	PageSize int
}

type ListResponse struct {
	Products  []Product `json:"products"`
	Cursor    string    `json:"cursor"`
	PreCursor string    `json:"pre_cursor"`
}

// --- Product CRUD ---

func (s *Service) List(ctx context.Context, req *ListRequest) (*ListResponse, error) {
	params := url.Values{}
	if req != nil {
		if req.Cursor != "" {
			params.Set("cursor", req.Cursor)
		}
		if req.PageSize > 0 {
			params.Set("page_size", fmt.Sprintf("%d", req.PageSize))
		}
	}
	var resp ListResponse
	if err := s.Client.Get(ctx, s.Client.BuildPath("products"), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s *Service) Create(ctx context.Context, p *Product) (*Product, error) {
	var resp struct {
		Product Product `json:"product"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("products"), map[string]interface{}{"product": p}, &resp); err != nil {
		return nil, err
	}
	return &resp.Product, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Product, error) {
	var resp struct {
		Product Product `json:"product"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("products/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Product, nil
}

func (s *Service) Update(ctx context.Context, id string, p *Product) (*Product, error) {
	var resp struct {
		Product Product `json:"product"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("products/%s", id)), map[string]interface{}{"product": p}, &resp); err != nil {
		return nil, err
	}
	return &resp.Product, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("products/%s", id)), nil)
}

func (s *Service) Count(ctx context.Context) (int, error) {
	var resp struct {
		Count int `json:"count"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("products/count"), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}

// --- Variants ---

func (s *Service) ListVariants(ctx context.Context, productID, cursor string, pageSize int) ([]Variant, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Variants []Variant `json:"variants"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("products/%s/variants", productID)), params, &resp); err != nil {
		return nil, err
	}
	return resp.Variants, nil
}

func (s *Service) CreateVariant(ctx context.Context, productID string, v *Variant) (*Variant, error) {
	var resp struct {
		Variant Variant `json:"variant"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("products/%s/variants", productID)), map[string]interface{}{"variant": v}, &resp); err != nil {
		return nil, err
	}
	return &resp.Variant, nil
}

func (s *Service) GetVariant(ctx context.Context, productID, variantID string) (*Variant, error) {
	var resp struct {
		Variant Variant `json:"variant"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("products/%s/variants/%s", productID, variantID)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Variant, nil
}

func (s *Service) UpdateVariant(ctx context.Context, productID, variantID string, v *Variant) (*Variant, error) {
	var resp struct {
		Variant Variant `json:"variant"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("products/%s/variants/%s", productID, variantID)), map[string]interface{}{"variant": v}, &resp); err != nil {
		return nil, err
	}
	return &resp.Variant, nil
}

func (s *Service) DeleteVariant(ctx context.Context, productID, variantID string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("products/%s/variants/%s", productID, variantID)), nil)
}

func (s *Service) UpdateVariantBySKU(ctx context.Context, sku string, v *Variant) (*Variant, error) {
	var resp struct {
		Variant Variant `json:"variant"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("variants/sku/%s", sku)), map[string]interface{}{"variant": v}, &resp); err != nil {
		return nil, err
	}
	return &resp.Variant, nil
}

// --- Images ---

func (s *Service) ListImages(ctx context.Context, productID string) ([]Image, error) {
	var resp struct {
		Images []Image `json:"images"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("products/%s/images", productID)), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Images, nil
}

func (s *Service) CreateImage(ctx context.Context, productID string, img *Image) (*Image, error) {
	var resp struct {
		Image Image `json:"image"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("products/%s/images", productID)), map[string]interface{}{"image": img}, &resp); err != nil {
		return nil, err
	}
	return &resp.Image, nil
}

func (s *Service) DeleteImage(ctx context.Context, productID, imageID string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("products/%s/images/%s", productID, imageID)), nil)
}

// --- Collections ---

func (s *Service) ListCollections(ctx context.Context, cursor string, pageSize int) ([]Collection, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Collections []Collection `json:"collections"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("collections"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Collections, nil
}

func (s *Service) CreateCollection(ctx context.Context, c *Collection) (*Collection, error) {
	var resp struct {
		Collection Collection `json:"collection"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("collections"), map[string]interface{}{"collection": c}, &resp); err != nil {
		return nil, err
	}
	return &resp.Collection, nil
}

func (s *Service) GetCollection(ctx context.Context, id string) (*Collection, error) {
	var resp struct {
		Collection Collection `json:"collection"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("collections/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Collection, nil
}

func (s *Service) UpdateCollection(ctx context.Context, id string, c *Collection) (*Collection, error) {
	var resp struct {
		Collection Collection `json:"collection"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("collections/%s", id)), map[string]interface{}{"collection": c}, &resp); err != nil {
		return nil, err
	}
	return &resp.Collection, nil
}

func (s *Service) DeleteCollection(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("collections/%s", id)), nil)
}

// --- Collects ---

func (s *Service) ListCollects(ctx context.Context, cursor string, pageSize int) ([]Collect, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Collects []Collect `json:"collects"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("collects"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Collects, nil
}

func (s *Service) CreateCollect(ctx context.Context, c *Collect) (*Collect, error) {
	var resp struct {
		Collect Collect `json:"collect"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("collects"), map[string]interface{}{"collect": c}, &resp); err != nil {
		return nil, err
	}
	return &resp.Collect, nil
}

func (s *Service) DeleteCollect(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("collects/%s", id)), nil)
}

// --- Categories ---

func (s *Service) ListCategories(ctx context.Context) ([]Category, error) {
	var resp struct {
		Categories []Category `json:"categories"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("categories"), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Categories, nil
}

// --- Comments ---

func (s *Service) CreateComment(ctx context.Context, c *Comment) (*Comment, error) {
	var resp struct {
		Comment Comment `json:"comment"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("comments"), map[string]interface{}{"comment": c}, &resp); err != nil {
		return nil, err
	}
	return &resp.Comment, nil
}

func (s *Service) BatchCreateComments(ctx context.Context, comments []Comment) ([]Comment, error) {
	var resp struct {
		Comments []Comment `json:"comments"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("comments/batch"), map[string]interface{}{"comments": comments}, &resp); err != nil {
		return nil, err
	}
	return resp.Comments, nil
}

func (s *Service) ListComments(ctx context.Context, cursor string, pageSize int) ([]Comment, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Comments []Comment `json:"comments"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("comments"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Comments, nil
}
