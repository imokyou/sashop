package inventory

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

func TestListItems(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Item{"inventory_items": {{ID: "i1", SKU: "SKU-001"}}})
})
	items, err := svc.ListItems(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(items) != 1 { t.Errorf("got %d", len(items)) }
}

func TestGetItem(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Item{"inventory_item": {ID: "i1", SKU: "SKU-001"}})
})
	item, err := svc.GetItem(context.Background(), "i1")
	if err != nil { t.Fatalf("error: %v", err) }
	if item.SKU != "SKU-001" { t.Errorf("sku = %q", item.SKU) }
}

func TestListLevels(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Level{"inventory_levels": {{InventoryItemID: "i1", Available: 50}}})
})
	levels, err := svc.ListLevels(context.Background(), "i1", "")
	if err != nil { t.Fatalf("error: %v", err) }
	if len(levels) != 1 || levels[0].Available != 50 { t.Errorf("levels = %+v", levels) }
}

func TestSetLevel(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Level{"inventory_level": {Available: 100}})
})
	lvl, err := svc.SetLevel(context.Background(), "i1", "loc1", 100)
	if err != nil { t.Fatalf("error: %v", err) }
	if lvl.Available != 100 { t.Errorf("available = %d", lvl.Available) }
}

func TestListSuppliers(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Supplier{"suppliers": {{ID: "s1", Name: "ACME"}}})
})
	sups, err := svc.ListSuppliers(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(sups) != 1 { t.Errorf("got %d", len(sups)) }
}

func TestCreateSupplier(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]Supplier{"supplier": {ID: "s1", Name: "ACME"}})
})
	s, err := svc.CreateSupplier(context.Background(), &Supplier{Name: "ACME"})
	if err != nil { t.Fatalf("error: %v", err) }
	if s.Name != "ACME" { t.Errorf("name = %q", s.Name) }
}

func TestListProcurements(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Procurement{"procurements": {{ID: "p1"}}})
})
	ps, err := svc.ListProcurements(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(ps) != 1 { t.Errorf("got %d", len(ps)) }
}

func TestCancelProcurement(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPatch { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Procurement{"procurement": {ID: "p1", Status: "cancelled"}})
})
	p, err := svc.CancelProcurement(context.Background(), "p1")
	if err != nil { t.Fatalf("error: %v", err) }
	if p.Status != "cancelled" { t.Errorf("status = %q", p.Status) }
}
