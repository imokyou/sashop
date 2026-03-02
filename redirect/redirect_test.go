package redirect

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
json.NewEncoder(w).Encode(ListResponse{Redirects: []URLRedirect{{ID: "r1", Path: "/old", Target: "/new"}}})
})
	resp, err := svc.List(context.Background(), "", 10)
	if err != nil { t.Fatalf("List() error: %v", err) }
	if len(resp.Redirects) != 1 { t.Errorf("got %d", len(resp.Redirects)) }
}

func TestCreate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]URLRedirect{"redirect": {ID: "new", Path: "/old"}})
})
	r, err := svc.Create(context.Background(), &URLRedirect{Path: "/old", Target: "/new"})
	if err != nil { t.Fatalf("Create() error: %v", err) }
	if r.ID != "new" { t.Errorf("ID = %q", r.ID) }
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]URLRedirect{"redirect": {ID: "r1"}})
})
	r, err := svc.Get(context.Background(), "r1")
	if err != nil { t.Fatalf("Get() error: %v", err) }
	if r.ID != "r1" { t.Errorf("ID = %q", r.ID) }
}

func TestDelete(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	if err := svc.Delete(context.Background(), "r1"); err != nil { t.Fatalf("Delete() error: %v", err) }
}

func TestSearch(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]URLRedirect{"redirects": {{ID: "r1"}}})
})
	results, err := svc.Search(context.Background(), "old")
	if err != nil { t.Fatalf("Search() error: %v", err) }
	if len(results) != 1 { t.Errorf("got %d", len(results)) }
}
