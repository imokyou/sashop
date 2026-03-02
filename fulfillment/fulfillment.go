package fulfillment

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Fulfillment struct {
	ID              string    `json:"id,omitempty"`
	OrderID         string    `json:"order_id,omitempty"`
	Status          string    `json:"status,omitempty"`
	TrackingCompany string    `json:"tracking_company,omitempty"`
	TrackingNumber  string    `json:"tracking_number,omitempty"`
	TrackingURL     string    `json:"tracking_url,omitempty"`
	LineItems       []Item    `json:"line_items,omitempty"`
	CreatedAt       time.Time `json:"created_at,omitempty"`
	UpdatedAt       time.Time `json:"updated_at,omitempty"`
}

type Item struct {
	ID        string `json:"id,omitempty"`
	VariantID string `json:"variant_id,omitempty"`
	Quantity  int    `json:"quantity,omitempty"`
}

type CarrierService struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Active      *bool  `json:"active,omitempty"`
	CallbackURL string `json:"callback_url,omitempty"`
}

func (s *Service) Create(ctx context.Context, orderID string, f *Fulfillment) (*Fulfillment, error) {
	var resp struct {
		Fulfillment Fulfillment `json:"fulfillment"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/fulfillments", orderID)), map[string]interface{}{"fulfillment": f}, &resp); err != nil {
		return nil, err
	}
	return &resp.Fulfillment, nil
}

func (s *Service) Get(ctx context.Context, orderID, id string) (*Fulfillment, error) {
	var resp struct {
		Fulfillment Fulfillment `json:"fulfillment"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/fulfillments/%s", orderID, id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Fulfillment, nil
}

func (s *Service) Update(ctx context.Context, orderID, id string, f *Fulfillment) (*Fulfillment, error) {
	var resp struct {
		Fulfillment Fulfillment `json:"fulfillment"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/fulfillments/%s", orderID, id)), map[string]interface{}{"fulfillment": f}, &resp); err != nil {
		return nil, err
	}
	return &resp.Fulfillment, nil
}

func (s *Service) Complete(ctx context.Context, orderID, id string) (*Fulfillment, error) {
	var resp struct {
		Fulfillment Fulfillment `json:"fulfillment"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/fulfillments/%s/complete", orderID, id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Fulfillment, nil
}

func (s *Service) Cancel(ctx context.Context, orderID, id string) (*Fulfillment, error) {
	var resp struct {
		Fulfillment Fulfillment `json:"fulfillment"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/fulfillments/%s/cancel", orderID, id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Fulfillment, nil
}

func (s *Service) List(ctx context.Context, orderID, cursor string, pageSize int) ([]Fulfillment, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Fulfillments []Fulfillment `json:"fulfillments"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/fulfillments", orderID)), params, &resp); err != nil {
		return nil, err
	}
	return resp.Fulfillments, nil
}

func (s *Service) Count(ctx context.Context, orderID string) (int, error) {
	var resp struct {
		Count int `json:"count"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("orders/%s/fulfillments/count", orderID)), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}

// --- Carrier Services ---

func (s *Service) ListCarrierServices(ctx context.Context) ([]CarrierService, error) {
	var resp struct {
		CarrierServices []CarrierService `json:"carrier_services"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("carrier_services"), nil, &resp); err != nil {
		return nil, err
	}
	return resp.CarrierServices, nil
}

func (s *Service) CreateCarrierService(ctx context.Context, cs *CarrierService) (*CarrierService, error) {
	var resp struct {
		CarrierService CarrierService `json:"carrier_service"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("carrier_services"), map[string]interface{}{"carrier_service": cs}, &resp); err != nil {
		return nil, err
	}
	return &resp.CarrierService, nil
}

func (s *Service) UpdateCarrierService(ctx context.Context, id string, cs *CarrierService) (*CarrierService, error) {
	var resp struct {
		CarrierService CarrierService `json:"carrier_service"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("carrier_services/%s", id)), map[string]interface{}{"carrier_service": cs}, &resp); err != nil {
		return nil, err
	}
	return &resp.CarrierService, nil
}

func (s *Service) DeleteCarrierService(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("carrier_services/%s", id)), nil)
}
