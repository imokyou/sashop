package analysis

import (
"context"
"encoding/json"
"net/http"
"net/http/httptest"
"testing"
"time"

"github.com/imokyou/sashop/internal/client"
)

func testService(t *testing.T, handler http.HandlerFunc) *Service {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := client.New(srv.URL, "test-token", &client.Config{
		HTTPClient: srv.Client(), APIVersion: "2025-06", MaxRetries: 0,
		RetryWaitMin: 1 * time.Millisecond, RetryWaitMax: 5 * time.Millisecond,
	})
	if err != nil { t.Fatalf("client.New() error: %v", err) }
	return &Service{Client: c}
}

func TestGetAnalysis(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Result{"result": {Data: []map[string]interface{}{{"visits": 100}}}})
})
	result, err := svc.GetAnalysis(context.Background(), &Request{StartDate: "2025-01-01", EndDate: "2025-01-31"})
	if err != nil { t.Fatalf("error: %v", err) }
	if len(result.Data) != 1 { t.Errorf("got %d", len(result.Data)) }
}

func TestGetAnalysisBySPU(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Result{"result": {Data: []map[string]interface{}{{"sku": "A1"}}}})
})
	result, err := svc.GetAnalysisBySPU(context.Background(), &Request{StartDate: "2025-01-01", EndDate: "2025-01-31"})
	if err != nil { t.Fatalf("error: %v", err) }
	if len(result.Data) != 1 { t.Errorf("got %d", len(result.Data)) }
}
