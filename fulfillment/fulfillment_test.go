package fulfillment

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

func TestCreate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost { t.Errorf("method = %s", r.Method) }
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]Fulfillment{"fulfillment": {ID: "f1", TrackingNumber: "123456"}})
})
	f, err := svc.Create(context.Background(), "ord-1", &Fulfillment{TrackingNumber: "123456"})
	if err != nil { t.Fatalf("error: %v", err) }
	if f.ID != "f1" { t.Errorf("ID = %q", f.ID) }
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Fulfillment{"fulfillment": {ID: "f1"}})
})
	f, err := svc.Get(context.Background(), "ord-1", "f1")
	if err != nil { t.Fatalf("error: %v", err) }
	if f.ID != "f1" { t.Errorf("ID = %q", f.ID) }
}

func TestComplete(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Fulfillment{"fulfillment": {ID: "f1", Status: "success"}})
})
	f, err := svc.Complete(context.Background(), "ord-1", "f1")
	if err != nil { t.Fatalf("error: %v", err) }
	if f.Status != "success" { t.Errorf("status = %q", f.Status) }
}

func TestCancel(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Fulfillment{"fulfillment": {ID: "f1", Status: "cancelled"}})
})
	f, err := svc.Cancel(context.Background(), "ord-1", "f1")
	if err != nil { t.Fatalf("error: %v", err) }
	if f.Status != "cancelled" { t.Errorf("status = %q", f.Status) }
}

func TestList(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Fulfillment{"fulfillments": {{ID: "f1"}}})
})
	fs, err := svc.List(context.Background(), "ord-1", "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(fs) != 1 { t.Errorf("got %d", len(fs)) }
}

func TestCount(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]int{"count": 2})
})
	c, err := svc.Count(context.Background(), "ord-1")
	if err != nil { t.Fatalf("error: %v", err) }
	if c != 2 { t.Errorf("count = %d", c) }
}

func TestListCarrierServices(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]CarrierService{"carrier_services": {{ID: "cs1", Name: "FedEx"}}})
})
	cs, err := svc.ListCarrierServices(context.Background())
	if err != nil { t.Fatalf("error: %v", err) }
	if len(cs) != 1 { t.Errorf("got %d", len(cs)) }
}

func TestCreateCarrierService(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]CarrierService{"carrier_service": {ID: "cs1", Name: "UPS"}})
})
	cs, err := svc.CreateCarrierService(context.Background(), &CarrierService{Name: "UPS"})
	if err != nil { t.Fatalf("error: %v", err) }
	if cs.Name != "UPS" { t.Errorf("name = %q", cs.Name) }
}
