package inventory

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Item struct {
	ID               string    `json:"id,omitempty"`
	SKU              string    `json:"sku,omitempty"`
	VariantID        string    `json:"variant_id,omitempty"`
	ProductID        string    `json:"product_id,omitempty"`
	RequiresShipping *bool     `json:"requires_shipping,omitempty"`
	Tracked          *bool     `json:"tracked,omitempty"`
	Cost             string    `json:"cost,omitempty"`
	CreatedAt        time.Time `json:"created_at,omitempty"`
	UpdatedAt        time.Time `json:"updated_at,omitempty"`
}

type Level struct {
	InventoryItemID string    `json:"inventory_item_id,omitempty"`
	LocationID      string    `json:"location_id,omitempty"`
	Available       int       `json:"available,omitempty"`
	UpdatedAt       time.Time `json:"updated_at,omitempty"`
}

type Supplier struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
	Note  string `json:"note,omitempty"`
}

type Procurement struct {
	ID         string    `json:"id,omitempty"`
	Status     string    `json:"status,omitempty"`
	SupplierID string    `json:"supplier_id,omitempty"`
	LocationID string    `json:"location_id,omitempty"`
	Note       string    `json:"note,omitempty"`
	CreatedAt  time.Time `json:"created_at,omitempty"`
}

type ProcurementItem struct {
	ID        string `json:"id,omitempty"`
	VariantID string `json:"variant_id,omitempty"`
	Quantity  int    `json:"quantity,omitempty"`
	Cost      string `json:"cost,omitempty"`
}

// --- Inventory Items ---

func (s *Service) ListItems(ctx context.Context, cursor string, pageSize int) ([]Item, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		InventoryItems []Item `json:"inventory_items"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("inventory_items"), params, &resp); err != nil {
		return nil, err
	}
	return resp.InventoryItems, nil
}

func (s *Service) GetItem(ctx context.Context, id string) (*Item, error) {
	var resp struct {
		InventoryItem Item `json:"inventory_item"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("inventory_items/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.InventoryItem, nil
}

func (s *Service) UpdateItem(ctx context.Context, id string, item *Item) (*Item, error) {
	var resp struct {
		InventoryItem Item `json:"inventory_item"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("inventory_items/%s", id)), map[string]interface{}{"inventory_item": item}, &resp); err != nil {
		return nil, err
	}
	return &resp.InventoryItem, nil
}

// --- Inventory Levels ---

func (s *Service) ListLevels(ctx context.Context, itemID, locationID string) ([]Level, error) {
	params := url.Values{}
	if itemID != "" {
		params.Set("inventory_item_id", itemID)
	}
	if locationID != "" {
		params.Set("location_id", locationID)
	}
	var resp struct {
		InventoryLevels []Level `json:"inventory_levels"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("inventory_levels"), params, &resp); err != nil {
		return nil, err
	}
	return resp.InventoryLevels, nil
}

func (s *Service) UpdateLevel(ctx context.Context, itemID, locationID string, available int) (*Level, error) {
	var resp struct {
		InventoryLevel Level `json:"inventory_level"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath("inventory_levels"), map[string]interface{}{"inventory_item_id": itemID, "location_id": locationID, "available": available}, &resp); err != nil {
		return nil, err
	}
	return &resp.InventoryLevel, nil
}

func (s *Service) SetLevel(ctx context.Context, itemID, locationID string, available int) (*Level, error) {
	var resp struct {
		InventoryLevel Level `json:"inventory_level"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("inventory_levels/set"), map[string]interface{}{"inventory_item_id": itemID, "location_id": locationID, "available": available}, &resp); err != nil {
		return nil, err
	}
	return &resp.InventoryLevel, nil
}

// --- Suppliers ---

func (s *Service) ListSuppliers(ctx context.Context, cursor string, pageSize int) ([]Supplier, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Suppliers []Supplier `json:"suppliers"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("suppliers"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Suppliers, nil
}

func (s *Service) CreateSupplier(ctx context.Context, sup *Supplier) (*Supplier, error) {
	var resp struct {
		Supplier Supplier `json:"supplier"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("suppliers"), map[string]interface{}{"supplier": sup}, &resp); err != nil {
		return nil, err
	}
	return &resp.Supplier, nil
}

func (s *Service) GetSupplier(ctx context.Context, id string) (*Supplier, error) {
	var resp struct {
		Supplier Supplier `json:"supplier"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("suppliers/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Supplier, nil
}

func (s *Service) UpdateSupplier(ctx context.Context, id string, sup *Supplier) (*Supplier, error) {
	var resp struct {
		Supplier Supplier `json:"supplier"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("suppliers/%s", id)), map[string]interface{}{"supplier": sup}, &resp); err != nil {
		return nil, err
	}
	return &resp.Supplier, nil
}

// --- Procurements ---

func (s *Service) ListProcurements(ctx context.Context, cursor string, pageSize int) ([]Procurement, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Procurements []Procurement `json:"procurements"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("procurements"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Procurements, nil
}

func (s *Service) CreateProcurement(ctx context.Context, p *Procurement) (*Procurement, error) {
	var resp struct {
		Procurement Procurement `json:"procurement"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("procurements"), map[string]interface{}{"procurement": p}, &resp); err != nil {
		return nil, err
	}
	return &resp.Procurement, nil
}

func (s *Service) GetProcurement(ctx context.Context, id string) (*Procurement, error) {
	var resp struct {
		Procurement Procurement `json:"procurement"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("procurements/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Procurement, nil
}

func (s *Service) CancelProcurement(ctx context.Context, id string) (*Procurement, error) {
	var resp struct {
		Procurement Procurement `json:"procurement"`
	}
	if err := s.Client.Patch(ctx, s.Client.BuildPath(fmt.Sprintf("procurements/%s/cancel", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Procurement, nil
}

func (s *Service) ReceiveProcurement(ctx context.Context, id string) (*Procurement, error) {
	var resp struct {
		Procurement Procurement `json:"procurement"`
	}
	if err := s.Client.Patch(ctx, s.Client.BuildPath(fmt.Sprintf("procurements/%s/receive", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Procurement, nil
}
