package custompage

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
json.NewEncoder(w).Encode(ListResponse{Pages: []Page{{ID: "p1", Title: "About"}}})
})
	resp, err := svc.List(context.Background(), "", 10)
	if err != nil { t.Fatalf("List() error: %v", err) }
	if len(resp.Pages) != 1 { t.Errorf("got %d pages", len(resp.Pages)) }
}

func TestCreate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]Page{"page": {ID: "new", Title: "New Page"}})
})
	p, err := svc.Create(context.Background(), &Page{Title: "New Page"})
	if err != nil { t.Fatalf("Create() error: %v", err) }
	if p.ID != "new" { t.Errorf("ID = %q", p.ID) }
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Page{"page": {ID: "p1", Title: "About"}})
})
	p, err := svc.Get(context.Background(), "p1")
	if err != nil { t.Fatalf("Get() error: %v", err) }
	if p.Title != "About" { t.Errorf("title = %q", p.Title) }
}

func TestUpdate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Page{"page": {ID: "p1", Title: "Updated"}})
})
	p, err := svc.Update(context.Background(), "p1", &Page{Title: "Updated"})
	if err != nil { t.Fatalf("Update() error: %v", err) }
	if p.Title != "Updated" { t.Errorf("title = %q", p.Title) }
}

func TestDelete(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	if err := svc.Delete(context.Background(), "p1"); err != nil { t.Fatalf("Delete() error: %v", err) }
}

func TestCount(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]int{"count": 3})
})
	c, err := svc.Count(context.Background())
	if err != nil { t.Fatalf("Count() error: %v", err) }
	if c != 3 { t.Errorf("count = %d", c) }
}

func TestSearch(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Page{"pages": {{ID: "p1", Title: "Found"}}})
})
	pages, err := svc.Search(context.Background(), "test")
	if err != nil { t.Fatalf("Search() error: %v", err) }
	if len(pages) != 1 { t.Errorf("got %d pages", len(pages)) }
}

func TestBatchDelete(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodDelete { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
})
	if err := svc.BatchDelete(context.Background(), []string{"p1", "p2"}); err != nil { t.Fatalf("BatchDelete() error: %v", err) }
}

func TestBatchGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Page{"pages": {{ID: "p1"}, {ID: "p2"}}})
})
	pages, err := svc.BatchGet(context.Background(), []string{"p1", "p2"})
	if err != nil { t.Fatalf("BatchGet() error: %v", err) }
	if len(pages) != 2 { t.Errorf("got %d pages", len(pages)) }
}
