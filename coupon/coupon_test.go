package coupon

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

func TestList(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(ListResponse{Coupons: []Coupon{{ID: "c1", Title: "10% Off"}}})
})
	resp, err := svc.List(context.Background(), "", 10)
	if err != nil { t.Fatalf("List() error: %v", err) }
	if len(resp.Coupons) != 1 { t.Errorf("got %d", len(resp.Coupons)) }
}

func TestReceive(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Coupon{"coupon": {ID: "c1", Code: "SAVE10"}})
})
	c, err := svc.Receive(context.Background(), "cust-1", "coupon-1")
	if err != nil { t.Fatalf("Receive() error: %v", err) }
	if c.Code != "SAVE10" { t.Errorf("code = %q", c.Code) }
}
