package billing

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type OneTimeCharge struct {
	ID              string    `json:"id,omitempty"`
	Name            string    `json:"name,omitempty"`
	Price           string    `json:"price,omitempty"`
	Status          string    `json:"status,omitempty"`
	ConfirmationURL string    `json:"confirmation_url,omitempty"`
	ReturnURL       string    `json:"return_url,omitempty"`
	Test            *bool     `json:"test,omitempty"`
	CreatedAt       time.Time `json:"created_at,omitempty"`
}

type RecurringCharge struct {
	ID              string    `json:"id,omitempty"`
	Name            string    `json:"name,omitempty"`
	Price           string    `json:"price,omitempty"`
	Status          string    `json:"status,omitempty"`
	ConfirmationURL string    `json:"confirmation_url,omitempty"`
	ReturnURL       string    `json:"return_url,omitempty"`
	TrialDays       int       `json:"trial_days,omitempty"`
	CappedAmount    string    `json:"capped_amount,omitempty"`
	Test            *bool     `json:"test,omitempty"`
	CreatedAt       time.Time `json:"created_at,omitempty"`
}

type UsageCharge struct {
	ID          string    `json:"id,omitempty"`
	Description string    `json:"description,omitempty"`
	Price       string    `json:"price,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
}

func (s *Service) ListOneTimeCharges(ctx context.Context, cursor string, pageSize int) ([]OneTimeCharge, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Charges []OneTimeCharge `json:"charges"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("application_charges"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Charges, nil
}

func (s *Service) CreateOneTimeCharge(ctx context.Context, c *OneTimeCharge) (*OneTimeCharge, error) {
	var resp struct {
		Charge OneTimeCharge `json:"charge"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("application_charges"), map[string]interface{}{"charge": c}, &resp); err != nil {
		return nil, err
	}
	return &resp.Charge, nil
}

func (s *Service) GetOneTimeCharge(ctx context.Context, id string) (*OneTimeCharge, error) {
	var resp struct {
		Charge OneTimeCharge `json:"charge"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("application_charges/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Charge, nil
}

func (s *Service) ListRecurringCharges(ctx context.Context, cursor string, pageSize int) ([]RecurringCharge, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Charges []RecurringCharge `json:"charges"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("recurring_application_charges"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Charges, nil
}

func (s *Service) CreateRecurringCharge(ctx context.Context, c *RecurringCharge) (*RecurringCharge, error) {
	var resp struct {
		Charge RecurringCharge `json:"charge"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("recurring_application_charges"), map[string]interface{}{"charge": c}, &resp); err != nil {
		return nil, err
	}
	return &resp.Charge, nil
}

func (s *Service) GetRecurringCharge(ctx context.Context, id string) (*RecurringCharge, error) {
	var resp struct {
		Charge RecurringCharge `json:"charge"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("recurring_application_charges/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Charge, nil
}

func (s *Service) CancelRecurringCharge(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("recurring_application_charges/%s", id)), nil)
}

func (s *Service) CreateUsageCharge(ctx context.Context, recurringID string, uc *UsageCharge) (*UsageCharge, error) {
	var resp struct {
		UsageCharge UsageCharge `json:"usage_charge"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("recurring_application_charges/%s/usage_charges", recurringID)), map[string]interface{}{"usage_charge": uc}, &resp); err != nil {
		return nil, err
	}
	return &resp.UsageCharge, nil
}
