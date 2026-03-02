package customer

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Customer struct {
	ID               string    `json:"id,omitempty"`
	Email            string    `json:"email,omitempty"`
	FirstName        string    `json:"first_name,omitempty"`
	LastName         string    `json:"last_name,omitempty"`
	Phone            string    `json:"phone,omitempty"`
	Note             string    `json:"note,omitempty"`
	Tags             string    `json:"tags,omitempty"`
	OrdersCount      int       `json:"orders_count,omitempty"`
	TotalSpent       string    `json:"total_spent,omitempty"`
	State            string    `json:"state,omitempty"`
	VerifiedEmail    *bool     `json:"verified_email,omitempty"`
	AcceptsMarketing *bool     `json:"accepts_marketing,omitempty"`
	Addresses        []Address `json:"addresses,omitempty"`
	DefaultAddress   *Address  `json:"default_address,omitempty"`
	CreatedAt        time.Time `json:"created_at,omitempty"`
	UpdatedAt        time.Time `json:"updated_at,omitempty"`
}

type Address struct {
	ID           string `json:"id,omitempty"`
	CustomerID   string `json:"customer_id,omitempty"`
	FirstName    string `json:"first_name,omitempty"`
	LastName     string `json:"last_name,omitempty"`
	Company      string `json:"company,omitempty"`
	Address1     string `json:"address1,omitempty"`
	Address2     string `json:"address2,omitempty"`
	City         string `json:"city,omitempty"`
	Province     string `json:"province,omitempty"`
	ProvinceCode string `json:"province_code,omitempty"`
	Country      string `json:"country,omitempty"`
	CountryCode  string `json:"country_code,omitempty"`
	Zip          string `json:"zip,omitempty"`
	Phone        string `json:"phone,omitempty"`
	Name         string `json:"name,omitempty"`
	Default      *bool  `json:"default,omitempty"`
}

func (s *Service) List(ctx context.Context, cursor string, pageSize int) ([]Customer, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Customers []Customer `json:"customers"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("customers"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Customers, nil
}

func (s *Service) Create(ctx context.Context, c *Customer) (*Customer, error) {
	var resp struct {
		Customer Customer `json:"customer"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("customers"), map[string]interface{}{"customer": c}, &resp); err != nil {
		return nil, err
	}
	return &resp.Customer, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Customer, error) {
	var resp struct {
		Customer Customer `json:"customer"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("customers/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Customer, nil
}

func (s *Service) Update(ctx context.Context, id string, c *Customer) (*Customer, error) {
	var resp struct {
		Customer Customer `json:"customer"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("customers/%s", id)), map[string]interface{}{"customer": c}, &resp); err != nil {
		return nil, err
	}
	return &resp.Customer, nil
}

func (s *Service) Count(ctx context.Context) (int, error) {
	var resp struct {
		Count int `json:"count"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("customers/count"), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}

// --- Address ---

func (s *Service) ListAddresses(ctx context.Context, customerID string) ([]Address, error) {
	var resp struct {
		Addresses []Address `json:"addresses"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("customers/%s/addresses", customerID)), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Addresses, nil
}

func (s *Service) CreateAddress(ctx context.Context, customerID string, a *Address) (*Address, error) {
	var resp struct {
		Address Address `json:"address"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("customers/%s/addresses", customerID)), map[string]interface{}{"address": a}, &resp); err != nil {
		return nil, err
	}
	return &resp.Address, nil
}

func (s *Service) GetAddress(ctx context.Context, customerID, addressID string) (*Address, error) {
	var resp struct {
		Address Address `json:"address"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("customers/%s/addresses/%s", customerID, addressID)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Address, nil
}

func (s *Service) UpdateAddress(ctx context.Context, customerID, addressID string, a *Address) (*Address, error) {
	var resp struct {
		Address Address `json:"address"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("customers/%s/addresses/%s", customerID, addressID)), map[string]interface{}{"address": a}, &resp); err != nil {
		return nil, err
	}
	return &resp.Address, nil
}

func (s *Service) DeleteAddress(ctx context.Context, customerID, addressID string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("customers/%s/addresses/%s", customerID, addressID)), nil)
}

func (s *Service) SetDefaultAddress(ctx context.Context, customerID, addressID string) (*Address, error) {
	var resp struct {
		Address Address `json:"address"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("customers/%s/addresses/%s/default", customerID, addressID)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Address, nil
}
