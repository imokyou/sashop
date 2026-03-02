package oauth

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

func TestGetAccessScopes(t *testing.T) {
	svc := testService(t, func(w http.ResponseWriter, r *http.Request) {
w.WriteHeader(200)
json.NewEncoder(w).Encode(map[string][]AccessScope{
"scopes": {{Handle: "read_products"}, {Handle: "write_orders"}},
})
})
	scopes, err := svc.GetAccessScopes(context.Background())
	if err != nil { t.Fatalf("GetAccessScopes() error: %v", err) }
	if len(scopes) != 2 { t.Errorf("got %d scopes", len(scopes)) }
	if scopes[0].Handle != "read_products" { t.Errorf("handle = %q", scopes[0].Handle) }
}
