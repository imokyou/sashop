package blog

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
json.NewEncoder(w).Encode(ListResponse{Blogs: []Blog{{ID: "b1", Title: "Tech"}}})
})
	resp, err := svc.List(context.Background(), "", 10)
	if err != nil { t.Fatalf("List() error: %v", err) }
	if len(resp.Blogs) != 1 { t.Errorf("got %d blogs", len(resp.Blogs)) }
}

func TestCreate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost { t.Errorf("method = %s", r.Method) }
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]Blog{"blog": {ID: "new", Title: "New Blog"}})
})
	b, err := svc.Create(context.Background(), &Blog{Title: "New Blog"})
	if err != nil { t.Fatalf("Create() error: %v", err) }
	if b.ID != "new" { t.Errorf("ID = %q", b.ID) }
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Blog{"blog": {ID: "b1", Title: "Tech"}})
})
	b, err := svc.Get(context.Background(), "b1")
	if err != nil { t.Fatalf("Get() error: %v", err) }
	if b.Title != "Tech" { t.Errorf("title = %q", b.Title) }
}

func TestUpdate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPut { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Blog{"blog": {ID: "b1", Title: "Updated"}})
})
	b, err := svc.Update(context.Background(), "b1", &Blog{Title: "Updated"})
	if err != nil { t.Fatalf("Update() error: %v", err) }
	if b.Title != "Updated" { t.Errorf("title = %q", b.Title) }
}

func TestDelete(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodDelete { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
})
	if err := svc.Delete(context.Background(), "b1"); err != nil { t.Fatalf("Delete() error: %v", err) }
}

func TestCount(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]int{"count": 5})
})
	c, err := svc.Count(context.Background())
	if err != nil { t.Fatalf("Count() error: %v", err) }
	if c != 5 { t.Errorf("count = %d", c) }
}
