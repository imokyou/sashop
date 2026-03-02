package analysis

import (
	"context"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Request struct {
	StartDate  string   `json:"start_date"`
	EndDate    string   `json:"end_date"`
	Metrics    []string `json:"metrics,omitempty"`
	Dimensions []string `json:"dimensions,omitempty"`
}

type Result struct {
	Data []map[string]interface{} `json:"data,omitempty"`
}

func (s *Service) GetAnalysis(ctx context.Context, req *Request) (*Result, error) {
	var resp struct {
		Result Result `json:"result"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("data_analysis"), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Result, nil
}

func (s *Service) GetAnalysisBySPU(ctx context.Context, req *Request) (*Result, error) {
	var resp struct {
		Result Result `json:"result"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("data_analysis/spu"), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Result, nil
}
