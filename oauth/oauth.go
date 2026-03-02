package oauth

import (
	"context"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type AccessScope struct {
	Handle      string `json:"handle,omitempty"`
	Description string `json:"description,omitempty"`
}

func (s *Service) GetAccessScopes(ctx context.Context) ([]AccessScope, error) {
	var resp struct {
		Scopes []AccessScope `json:"scopes"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("oauth/access_scopes"), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Scopes, nil
}
