package discount

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type PriceRule struct {
	ID                        string                 `json:"id,omitempty"`
	Title                     string                 `json:"title,omitempty"`
	TargetType                string                 `json:"target_type,omitempty"`
	TargetSelection           string                 `json:"target_selection,omitempty"`
	AllocationMethod          string                 `json:"allocation_method,omitempty"`
	ValueType                 string                 `json:"value_type,omitempty"`
	Value                     string                 `json:"value,omitempty"`
	OncePerCustomer           *bool                  `json:"once_per_customer,omitempty"`
	UsageLimit                int                    `json:"usage_limit,omitempty"`
	StartsAt                  string                 `json:"starts_at,omitempty"`
	EndsAt                    string                 `json:"ends_at,omitempty"`
	PrerequisiteQuantityRange map[string]interface{} `json:"prerequisite_quantity_range,omitempty"`
	PrerequisiteSubtotalRange map[string]interface{} `json:"prerequisite_subtotal_range,omitempty"`
	EntitledProductIDs        []string               `json:"entitled_product_ids,omitempty"`
	EntitledVariantIDs        []string               `json:"entitled_variant_ids,omitempty"`
	EntitledCollectionIDs     []string               `json:"entitled_collection_ids,omitempty"`
	CreatedAt                 time.Time              `json:"created_at,omitempty"`
	UpdatedAt                 time.Time              `json:"updated_at,omitempty"`
}

type DiscountCode struct {
	ID          string    `json:"id,omitempty"`
	PriceRuleID string    `json:"price_rule_id,omitempty"`
	Code        string    `json:"code,omitempty"`
	UsageCount  int       `json:"usage_count,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

type Popup struct {
	ID     string `json:"id,omitempty"`
	Title  string `json:"title,omitempty"`
	Status string `json:"status,omitempty"`
	Type   string `json:"type,omitempty"`
}

type FlashSale struct {
	ID       string `json:"id,omitempty"`
	Title    string `json:"title,omitempty"`
	Status   string `json:"status,omitempty"`
	StartsAt string `json:"starts_at,omitempty"`
	EndsAt   string `json:"ends_at,omitempty"`
}

// --- Popups ---

func (s *Service) ListPopups(ctx context.Context, cursor string, pageSize int) ([]Popup, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Popups []Popup `json:"popups"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("popups"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Popups, nil
}

func (s *Service) GetSalesPopConfig(ctx context.Context) (map[string]interface{}, error) {
	var resp map[string]interface{}
	if err := s.Client.Get(ctx, s.Client.BuildPath("sales_pop"), nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// --- Price Rules ---

func (s *Service) ListPriceRules(ctx context.Context, cursor string, pageSize int) ([]PriceRule, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		PriceRules []PriceRule `json:"price_rules"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("price_rules"), params, &resp); err != nil {
		return nil, err
	}
	return resp.PriceRules, nil
}

func (s *Service) CreatePriceRule(ctx context.Context, pr *PriceRule) (*PriceRule, error) {
	var resp struct {
		PriceRule PriceRule `json:"price_rule"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("price_rules"), map[string]interface{}{"price_rule": pr}, &resp); err != nil {
		return nil, err
	}
	return &resp.PriceRule, nil
}

func (s *Service) GetPriceRule(ctx context.Context, id string) (*PriceRule, error) {
	var resp struct {
		PriceRule PriceRule `json:"price_rule"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("price_rules/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.PriceRule, nil
}

func (s *Service) UpdatePriceRule(ctx context.Context, id string, pr *PriceRule) (*PriceRule, error) {
	var resp struct {
		PriceRule PriceRule `json:"price_rule"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("price_rules/%s", id)), map[string]interface{}{"price_rule": pr}, &resp); err != nil {
		return nil, err
	}
	return &resp.PriceRule, nil
}

func (s *Service) DeletePriceRule(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("price_rules/%s", id)), nil)
}

func (s *Service) CountPriceRules(ctx context.Context) (int, error) {
	var resp struct {
		Count int `json:"count"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("price_rules/count"), nil, &resp); err != nil {
		return 0, err
	}
	return resp.Count, nil
}

// --- Discount Codes ---

func (s *Service) ListDiscountCodes(ctx context.Context, priceRuleID, cursor string, pageSize int) ([]DiscountCode, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		DiscountCodes []DiscountCode `json:"discount_codes"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("price_rules/%s/discount_codes", priceRuleID)), params, &resp); err != nil {
		return nil, err
	}
	return resp.DiscountCodes, nil
}

func (s *Service) CreateDiscountCode(ctx context.Context, priceRuleID string, dc *DiscountCode) (*DiscountCode, error) {
	var resp struct {
		DiscountCode DiscountCode `json:"discount_code"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("price_rules/%s/discount_codes", priceRuleID)), map[string]interface{}{"discount_code": dc}, &resp); err != nil {
		return nil, err
	}
	return &resp.DiscountCode, nil
}

func (s *Service) BatchCreateDiscountCodes(ctx context.Context, priceRuleID string, codes []DiscountCode) ([]DiscountCode, error) {
	var resp struct {
		DiscountCodes []DiscountCode `json:"discount_codes"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("price_rules/%s/discount_codes/batch", priceRuleID)), map[string]interface{}{"discount_codes": codes}, &resp); err != nil {
		return nil, err
	}
	return resp.DiscountCodes, nil
}

func (s *Service) GetDiscountCode(ctx context.Context, priceRuleID, codeID string) (*DiscountCode, error) {
	var resp struct {
		DiscountCode DiscountCode `json:"discount_code"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("price_rules/%s/discount_codes/%s", priceRuleID, codeID)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.DiscountCode, nil
}

func (s *Service) UpdateDiscountCode(ctx context.Context, priceRuleID, codeID string, dc *DiscountCode) (*DiscountCode, error) {
	var resp struct {
		DiscountCode DiscountCode `json:"discount_code"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("price_rules/%s/discount_codes/%s", priceRuleID, codeID)), map[string]interface{}{"discount_code": dc}, &resp); err != nil {
		return nil, err
	}
	return &resp.DiscountCode, nil
}

func (s *Service) DeleteDiscountCode(ctx context.Context, priceRuleID, codeID string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("price_rules/%s/discount_codes/%s", priceRuleID, codeID)), nil)
}

func (s *Service) SearchDiscountCodes(ctx context.Context, priceRuleID, keyword string) ([]DiscountCode, error) {
	params := url.Values{}
	if keyword != "" {
		params.Set("keyword", keyword)
	}
	var resp struct {
		DiscountCodes []DiscountCode `json:"discount_codes"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("price_rules/%s/discount_codes/search", priceRuleID)), params, &resp); err != nil {
		return nil, err
	}
	return resp.DiscountCodes, nil
}

func (s *Service) ListAllDiscountCodes(ctx context.Context, cursor string, pageSize int) ([]DiscountCode, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		DiscountCodes []DiscountCode `json:"discount_codes"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("discount_codes"), params, &resp); err != nil {
		return nil, err
	}
	return resp.DiscountCodes, nil
}

// --- Flash Sales & Rebates ---

func (s *Service) ListFlashSales(ctx context.Context, cursor string, pageSize int) ([]FlashSale, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		FlashSales []FlashSale `json:"flash_sales"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("flash_sales"), params, &resp); err != nil {
		return nil, err
	}
	return resp.FlashSales, nil
}

func (s *Service) ListRebates(ctx context.Context, cursor string, pageSize int) ([]map[string]interface{}, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Rebates []map[string]interface{} `json:"rebates"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("rebates"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Rebates, nil
}
