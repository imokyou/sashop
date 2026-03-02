package giftcard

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
json.NewEncoder(w).Encode(map[string][]GiftCard{"gift_cards": {{ID: "gc1", Balance: "50.00"}}})
})
	gcs, err := svc.List(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(gcs) != 1 { t.Errorf("got %d", len(gcs)) }
}

func TestCreate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]GiftCard{"gift_card": {ID: "gc1"}})
})
	gc, err := svc.Create(context.Background(), &GiftCard{InitialValue: "100.00"})
	if err != nil { t.Fatalf("error: %v", err) }
	if gc.ID != "gc1" { t.Errorf("ID = %q", gc.ID) }
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]GiftCard{"gift_card": {ID: "gc1", Code: "GIFT-123"}})
})
	gc, err := svc.Get(context.Background(), "gc1")
	if err != nil { t.Fatalf("error: %v", err) }
	if gc.Code != "GIFT-123" { t.Errorf("code = %q", gc.Code) }
}

func TestDisable(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]GiftCard{"gift_card": {ID: "gc1", Status: "disabled"}})
})
	gc, err := svc.Disable(context.Background(), "gc1")
	if err != nil { t.Fatalf("error: %v", err) }
	if gc.Status != "disabled" { t.Errorf("status = %q", gc.Status) }
}

func TestBatchCreate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]GiftCard{"gift_cards": {{ID: "gc1"}, {ID: "gc2"}}})
})
	gcs, err := svc.BatchCreate(context.Background(), []GiftCard{{InitialValue: "50"}, {InitialValue: "100"}})
	if err != nil { t.Fatalf("error: %v", err) }
	if len(gcs) != 2 { t.Errorf("got %d", len(gcs)) }
}
