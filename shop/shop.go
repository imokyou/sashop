package shop

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Shop struct {
	ID               string `json:"id,omitempty"`
	Name             string `json:"name,omitempty"`
	Email            string `json:"email,omitempty"`
	Domain           string `json:"domain,omitempty"`
	MyshoplazaDomain string `json:"myshoplaza_domain,omitempty"`
	Phone            string `json:"phone,omitempty"`
	Address1         string `json:"address1,omitempty"`
	City             string `json:"city,omitempty"`
	Province         string `json:"province,omitempty"`
	Country          string `json:"country,omitempty"`
	CountryCode      string `json:"country_code,omitempty"`
	Zip              string `json:"zip,omitempty"`
	Currency         string `json:"currency,omitempty"`
	Timezone         string `json:"timezone,omitempty"`
	WeightUnit       string `json:"weight_unit,omitempty"`
	PlanName         string `json:"plan_name,omitempty"`
}

type Location struct {
	ID        string    `json:"id,omitempty"`
	Name      string    `json:"name,omitempty"`
	Address1  string    `json:"address1,omitempty"`
	City      string    `json:"city,omitempty"`
	Province  string    `json:"province,omitempty"`
	Country   string    `json:"country,omitempty"`
	Zip       string    `json:"zip,omitempty"`
	Active    *bool     `json:"active,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type Metafield struct {
	ID            string    `json:"id,omitempty"`
	Namespace     string    `json:"namespace,omitempty"`
	Key           string    `json:"key,omitempty"`
	Value         string    `json:"value,omitempty"`
	ValueType     string    `json:"value_type,omitempty"`
	OwnerID       string    `json:"owner_id,omitempty"`
	OwnerResource string    `json:"owner_resource,omitempty"`
	CreatedAt     time.Time `json:"created_at,omitempty"`
	UpdatedAt     time.Time `json:"updated_at,omitempty"`
}

type ScriptTag struct {
	ID           string `json:"id,omitempty"`
	Src          string `json:"src,omitempty"`
	Event        string `json:"event,omitempty"`
	DisplayScope string `json:"display_scope,omitempty"`
}

func (s *Service) Get(ctx context.Context) (*Shop, error) {
	var resp struct {
		Shop Shop `json:"shop"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("shop"), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Shop, nil
}

func (s *Service) Update(ctx context.Context, shop *Shop) (*Shop, error) {
	var resp struct {
		Shop Shop `json:"shop"`
	}
	if err := s.Client.Patch(ctx, s.Client.BuildPath("shop"), map[string]interface{}{"shop": shop}, &resp); err != nil {
		return nil, err
	}
	return &resp.Shop, nil
}

// --- Locations ---

func (s *Service) ListLocations(ctx context.Context, cursor string, pageSize int) ([]Location, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Locations []Location `json:"locations"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("locations"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Locations, nil
}

func (s *Service) GetLocation(ctx context.Context, id string) (*Location, error) {
	var resp struct {
		Location Location `json:"location"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("locations/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Location, nil
}

func (s *Service) CountLocations(ctx context.Context) (int, error) {
	var resp struct {
		Count int `json:"count"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("locations/count"), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}

// --- Metafields ---

func (s *Service) ListMetafields(ctx context.Context, ownerResource, ownerID, cursor string, pageSize int) ([]Metafield, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Metafields []Metafield `json:"metafields"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("%s/%s/metafields", ownerResource, ownerID)), params, &resp); err != nil {
		return nil, err
	}
	return resp.Metafields, nil
}

func (s *Service) CreateMetafield(ctx context.Context, ownerResource, ownerID string, mf *Metafield) (*Metafield, error) {
	var resp struct {
		Metafield Metafield `json:"metafield"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("%s/%s/metafields", ownerResource, ownerID)), map[string]interface{}{"metafield": mf}, &resp); err != nil {
		return nil, err
	}
	return &resp.Metafield, nil
}

func (s *Service) UpdateMetafield(ctx context.Context, ownerResource, ownerID, id string, mf *Metafield) (*Metafield, error) {
	var resp struct {
		Metafield Metafield `json:"metafield"`
	}
	if err := s.Client.Patch(ctx, s.Client.BuildPath(fmt.Sprintf("%s/%s/metafields/%s", ownerResource, ownerID, id)), map[string]interface{}{"metafield": mf}, &resp); err != nil {
		return nil, err
	}
	return &resp.Metafield, nil
}

func (s *Service) DeleteMetafield(ctx context.Context, ownerResource, ownerID, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("%s/%s/metafields/%s", ownerResource, ownerID, id)), nil)
}

// --- Script Tags ---

func (s *Service) ListScriptTags(ctx context.Context, cursor string, pageSize int) ([]ScriptTag, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		ScriptTags []ScriptTag `json:"script_tags"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("script_tags"), params, &resp); err != nil {
		return nil, err
	}
	return resp.ScriptTags, nil
}

func (s *Service) CreateScriptTag(ctx context.Context, st *ScriptTag) (*ScriptTag, error) {
	var resp struct {
		ScriptTag ScriptTag `json:"script_tag"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("script_tags"), map[string]interface{}{"script_tag": st}, &resp); err != nil {
		return nil, err
	}
	return &resp.ScriptTag, nil
}

func (s *Service) DeleteScriptTag(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("script_tags/%s", id)), nil)
}
