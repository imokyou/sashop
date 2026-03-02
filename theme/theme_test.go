package theme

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
json.NewEncoder(w).Encode(map[string][]Theme{"themes": {{ID: "t1", Name: "Dawn"}}})
})
	themes, err := svc.List(context.Background())
	if err != nil { t.Fatalf("error: %v", err) }
	if len(themes) != 1 { t.Errorf("got %d", len(themes)) }
}

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Theme{"theme": {ID: "t1", Name: "Dawn"}})
})
	th, err := svc.Get(context.Background(), "t1")
	if err != nil { t.Fatalf("error: %v", err) }
	if th.Name != "Dawn" { t.Errorf("name = %q", th.Name) }
}

func TestDelete(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	if err := svc.Delete(context.Background(), "t1"); err != nil { t.Fatalf("error: %v", err) }
}

func TestGetDefault(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Theme{"theme": {ID: "t1", Role: "main"}})
})
	th, err := svc.GetDefault(context.Background())
	if err != nil { t.Fatalf("error: %v", err) }
	if th.Role != "main" { t.Errorf("role = %q", th.Role) }
}

func TestPublish(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPatch { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Theme{"theme": {ID: "t1"}})
})
	_, err := svc.Publish(context.Background(), "t1")
	if err != nil { t.Fatalf("error: %v", err) }
}

func TestGetDocTree(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]File{"files": {{Key: "layout/theme.liquid"}}})
})
	files, err := svc.GetDocTree(context.Background(), "t1")
	if err != nil { t.Fatalf("error: %v", err) }
	if len(files) != 1 { t.Errorf("got %d", len(files)) }
}

func TestCreateFile(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]File{"file": {Key: "templates/new.liquid"}})
})
	f, err := svc.CreateFile(context.Background(), "t1", &File{Key: "templates/new.liquid", Value: "<h1>Hi</h1>"})
	if err != nil { t.Fatalf("error: %v", err) }
	if f.Key != "templates/new.liquid" { t.Errorf("key = %q", f.Key) }
}

func TestRenameFile(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPut { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]File{"file": {Key: "new.liquid"}})
})
	f, err := svc.RenameFile(context.Background(), "t1", "old.liquid", "new.liquid")
	if err != nil { t.Fatalf("error: %v", err) }
	if f.Key != "new.liquid" { t.Errorf("key = %q", f.Key) }
}
