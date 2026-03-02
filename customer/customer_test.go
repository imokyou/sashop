package customer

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
json.NewEncoder(w).Encode(map[string][]Customer{"customers": {{ID: "c1", Email: "a@b.com"}}})
})
	custs, err := svc.List(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(custs) != 1 { t.Errorf("got %d", len(custs)) }
}

func TestCreate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]Customer{"customer": {ID: "c1", Email: "a@b.com"}})
})
	c, err := svc.Create(context.Background(), &Customer{Email: "a@b.com"})
	if err != nil { t.Fatalf("error: %v", err) }
	if c.ID != "c1" { t.Errorf("ID = %q", c.ID) }
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Customer{"customer": {ID: "c1", FirstName: "Alice"}})
})
	c, err := svc.Get(context.Background(), "c1")
	if err != nil { t.Fatalf("error: %v", err) }
	if c.FirstName != "Alice" { t.Errorf("name = %q", c.FirstName) }
}

func TestCount(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]int{"count": 100})
})
	c, err := svc.Count(context.Background())
	if err != nil { t.Fatalf("error: %v", err) }
	if c != 100 { t.Errorf("count = %d", c) }
}

func TestListAddresses(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Address{"addresses": {{ID: "a1", City: "NYC"}}})
})
	addrs, err := svc.ListAddresses(context.Background(), "c1")
	if err != nil { t.Fatalf("error: %v", err) }
	if len(addrs) != 1 { t.Errorf("got %d", len(addrs)) }
}

func TestCreateAddress(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]Address{"address": {ID: "a1"}})
})
	a, err := svc.CreateAddress(context.Background(), "c1", &Address{City: "NYC"})
	if err != nil { t.Fatalf("error: %v", err) }
	if a.ID != "a1" { t.Errorf("ID = %q", a.ID) }
}

func TestDeleteAddress(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	if err := svc.DeleteAddress(context.Background(), "c1", "a1"); err != nil { t.Fatalf("error: %v", err) }
}

func TestSetDefaultAddress(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPut { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Address{"address": {ID: "a1"}})
})
	a, err := svc.SetDefaultAddress(context.Background(), "c1", "a1")
	if err != nil { t.Fatalf("error: %v", err) }
	if a.ID != "a1" { t.Errorf("ID = %q", a.ID) }
}
