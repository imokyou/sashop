package tracking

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

func TestListCarriers(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Carrier{"carriers": {{ID: "c1", Name: "FedEx", Code: "fedex"}}})
})
	carriers, err := svc.ListCarriers(context.Background())
	if err != nil { t.Fatalf("error: %v", err) }
	if len(carriers) != 1 { t.Errorf("got %d", len(carriers)) }
}

func TestDetectCarrier(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Carrier{"carriers": {{Code: "ups"}}})
})
	carriers, err := svc.DetectCarrier(context.Background(), "1Z999AA10123456784")
	if err != nil { t.Fatalf("error: %v", err) }
	if len(carriers) != 1 { t.Errorf("got %d", len(carriers)) }
}

func TestGetAvailableShippingLines(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]ShippingLine{"shipping_lines": {{Title: "Standard", Price: "5.99"}}})
})
	lines, err := svc.GetAvailableShippingLines(context.Background(), map[string]string{"country": "US"})
	if err != nil { t.Fatalf("error: %v", err) }
	if len(lines) != 1 { t.Errorf("got %d", len(lines)) }
}
