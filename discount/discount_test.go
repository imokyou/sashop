package discount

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

func TestListPriceRules(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]PriceRule{"price_rules": {{ID: "pr1", Title: "Summer Sale"}}})
})
	rules, err := svc.ListPriceRules(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(rules) != 1 { t.Errorf("got %d", len(rules)) }
}

func TestCreatePriceRule(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]PriceRule{"price_rule": {ID: "pr1"}})
})
	pr, err := svc.CreatePriceRule(context.Background(), &PriceRule{Title: "Test"})
	if err != nil { t.Fatalf("error: %v", err) }
	if pr.ID != "pr1" { t.Errorf("ID = %q", pr.ID) }
}

func TestDeletePriceRule(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	if err := svc.DeletePriceRule(context.Background(), "pr1"); err != nil { t.Fatalf("error: %v", err) }
}

func TestListDiscountCodes(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]DiscountCode{"discount_codes": {{ID: "dc1", Code: "SAVE"}}})
})
	codes, err := svc.ListDiscountCodes(context.Background(), "pr1", "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(codes) != 1 { t.Errorf("got %d", len(codes)) }
}

func TestListPopups(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Popup{"popups": {{ID: "pop1"}}})
})
	popups, err := svc.ListPopups(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(popups) != 1 { t.Errorf("got %d", len(popups)) }
}

func TestListFlashSales(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]FlashSale{"flash_sales": {{ID: "fs1"}}})
})
	sales, err := svc.ListFlashSales(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(sales) != 1 { t.Errorf("got %d", len(sales)) }
}

func TestCountPriceRules(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]int{"count": 7})
})
	c, err := svc.CountPriceRules(context.Background())
	if err != nil { t.Fatalf("error: %v", err) }
	if c != 7 { t.Errorf("count = %d", c) }
}
