package tracking

import (
	"context"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Carrier struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
}

type ShippingLine struct {
	Title  string `json:"title,omitempty"`
	Price  string `json:"price,omitempty"`
	Code   string `json:"code,omitempty"`
	Source string `json:"source,omitempty"`
}

func (s *Service) ListCarriers(ctx context.Context) ([]Carrier, error) {
	var resp struct {
		Carriers []Carrier `json:"carriers"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("tracking/carriers"), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Carriers, nil
}

func (s *Service) DetectCarrier(ctx context.Context, trackingNumber string) ([]Carrier, error) {
	var resp struct {
		Carriers []Carrier `json:"carriers"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("tracking/carriers/detect?tracking_number="+trackingNumber), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Carriers, nil
}

func (s *Service) GetAvailableShippingLines(ctx context.Context, req interface{}) ([]ShippingLine, error) {
	var resp struct {
		ShippingLines []ShippingLine `json:"shipping_lines"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("shipping_lines"), req, &resp); err != nil {
		return nil, err
	}
	return resp.ShippingLines, nil
}
