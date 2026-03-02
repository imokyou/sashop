package shop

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

func TestGet(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Shop{"shop": {ID: "s1", Name: "My Store", Currency: "USD"}})
})
	s, err := svc.Get(context.Background())
	if err != nil { t.Fatalf("error: %v", err) }
	if s.Name != "My Store" { t.Errorf("name = %q", s.Name) }
}

func TestUpdate(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPatch { t.Errorf("method = %s", r.Method) }
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]Shop{"shop": {ID: "s1", Name: "Updated Store"}})
})
	s, err := svc.Update(context.Background(), &Shop{Name: "Updated Store"})
	if err != nil { t.Fatalf("error: %v", err) }
	if s.Name != "Updated Store" { t.Errorf("name = %q", s.Name) }
}

func TestListLocations(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Location{"locations": {{ID: "l1", Name: "Main"}}})
})
	locs, err := svc.ListLocations(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(locs) != 1 { t.Errorf("got %d", len(locs)) }
}

func TestCountLocations(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string]int{"count": 3})
})
	c, err := svc.CountLocations(context.Background())
	if err != nil { t.Fatalf("error: %v", err) }
	if c != 3 { t.Errorf("count = %d", c) }
}

func TestListMetafields(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]Metafield{"metafields": {{ID: "m1", Key: "color"}}})
})
	mfs, err := svc.ListMetafields(context.Background(), "products", "p1", "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(mfs) != 1 { t.Errorf("got %d", len(mfs)) }
}

func TestCreateMetafield(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(201)
json.NewEncoder(w).Encode(map[string]Metafield{"metafield": {ID: "m1", Key: "color", Value: "red"}})
})
	mf, err := svc.CreateMetafield(context.Background(), "products", "p1", &Metafield{Key: "color", Value: "red"})
	if err != nil { t.Fatalf("error: %v", err) }
	if mf.Value != "red" { t.Errorf("value = %q", mf.Value) }
}

func TestDeleteMetafield(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	if err := svc.DeleteMetafield(context.Background(), "products", "p1", "m1"); err != nil { t.Fatalf("error: %v", err) }
}

func TestListScriptTags(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]ScriptTag{"script_tags": {{ID: "st1", Src: "https://example.com/app.js"}}})
})
	sts, err := svc.ListScriptTags(context.Background(), "", 10)
	if err != nil { t.Fatalf("error: %v", err) }
	if len(sts) != 1 { t.Errorf("got %d", len(sts)) }
}

func TestDeleteScriptTag(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	if err := svc.DeleteScriptTag(context.Background(), "st1"); err != nil { t.Fatalf("error: %v", err) }
}
