package payment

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

func TestListPaymentOrders(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]PaymentOrder{"payment_orders": {{ID: "po1", Amount: "99.99"}}})
})
	orders, err := svc.ListPaymentOrders(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(orders) != 1 { t.Errorf("got %d", len(orders)) }
}

func TestGetPaymentOrder(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]PaymentOrder{"payment_order": {ID: "po1"}})
})
	po, err := svc.GetPaymentOrder(context.Background(), "po1")
	if err != nil { t.Fatalf("error: %v", err) }
	if po.ID != "po1" { t.Errorf("ID = %q", po.ID) }
}

func TestListDisputes(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Dispute{"disputes": {{ID: "d1", Reason: "fraud"}}})
})
	disputes, err := svc.ListDisputes(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(disputes) != 1 { t.Errorf("got %d", len(disputes)) }
}

func TestListSettlements(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Settlement{"settlements": {{ID: "s1"}}})
})
	settlements, err := svc.ListSettlements(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(settlements) != 1 { t.Errorf("got %d", len(settlements)) }
}
