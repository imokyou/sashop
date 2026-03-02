package billing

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

func TestListOneTimeCharges(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]OneTimeCharge{"charges": {{ID: "ch1", Name: "Setup Fee"}}})
})
	charges, err := svc.ListOneTimeCharges(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(charges) != 1 { t.Errorf("got %d", len(charges)) }
}

func TestCreateOneTimeCharge(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]OneTimeCharge{"charge": {ID: "ch1", ConfirmationURL: "https://example.com"}})
})
	ch, err := svc.CreateOneTimeCharge(context.Background(), &OneTimeCharge{Name: "Setup", Price: "9.99"})
	if err != nil { t.Fatalf("error: %v", err) }
	if ch.ConfirmationURL == "" { t.Error("confirmation_url empty") }
}

func TestListRecurringCharges(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]RecurringCharge{"charges": {{ID: "rc1"}}})
})
	charges, err := svc.ListRecurringCharges(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(charges) != 1 { t.Errorf("got %d", len(charges)) }
}

func TestCancelRecurringCharge(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	if err := svc.CancelRecurringCharge(context.Background(), "rc1"); err != nil { t.Fatalf("error: %v", err) }
}

func TestCreateUsageCharge(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]UsageCharge{"usage_charge": {ID: "uc1", Price: "1.00"}})
})
	uc, err := svc.CreateUsageCharge(context.Background(), "rc1", &UsageCharge{Description: "API call", Price: "1.00"})
	if err != nil { t.Fatalf("error: %v", err) }
	if uc.Price != "1.00" { t.Errorf("price = %q", uc.Price) }
}
