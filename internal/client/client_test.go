package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func testClient(t *testing.T, handler http.HandlerFunc, opts ...func(*Config)) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	cfg := &Config{
		HTTPClient:   srv.Client(),
		APIVersion:   "2025-06",
		MaxRetries:   0,
		RetryWaitMin: 10 * time.Millisecond,
		RetryWaitMax: 50 * time.Millisecond,
	}
	for _, o := range opts {
		o(cfg)
	}

	c, err := New(srv.URL, "test-token-123", cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	return c
}

// ---------------------------------------------------------------------------
// New() validation
// ---------------------------------------------------------------------------

func TestNew_EmptyDomain(t *testing.T) {
	_, err := New("", "token", nil)
	if err == nil {
		t.Fatal("expected error for empty domain")
	}
	if !strings.Contains(err.Error(), "storeDomain") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestNew_EmptyToken_NoProvider(t *testing.T) {
	_, err := New("mystore.com", "", nil)
	if err == nil {
		t.Fatal("expected error for empty token without provider")
	}
}

func TestNew_EmptyToken_WithProvider(t *testing.T) {
	provider := NewStaticTokenProvider("from-provider")
	cfg := DefaultConfig()
	cfg.TokenProvider = provider

	c, err := New("mystore.com", "", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := c.getToken(); got != "from-provider" {
		t.Errorf("token = %q, want %q", got, "from-provider")
	}
}

func TestNew_DefaultsApplied(t *testing.T) {
	c, err := New("mystore.com", "tok", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.apiVersion != "2025-06" {
		t.Errorf("apiVersion = %q, want %q", c.apiVersion, "2025-06")
	}
	if c.maxRetries != 3 {
		t.Errorf("maxRetries = %d, want %d", c.maxRetries, 3)
	}
	if !strings.HasPrefix(c.baseURL, "https://") {
		t.Errorf("baseURL = %q, want https:// prefix", c.baseURL)
	}
}

func TestNew_ValidateConfig(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxRetries = -1
	_, err := New("mystore.com", "tok", cfg)
	if err == nil {
		t.Fatal("expected validation error for MaxRetries < 0")
	}
}

func TestNew_HTTPSPrefix(t *testing.T) {
	c, _ := New("mystore.com", "tok", nil)
	if c.baseURL != "https://mystore.com" {
		t.Errorf("baseURL = %q", c.baseURL)
	}

	c2, _ := New("http://mystore.com", "tok", nil)
	if c2.baseURL != "http://mystore.com" {
		t.Errorf("baseURL = %q", c2.baseURL)
	}
}

// ---------------------------------------------------------------------------
// BuildPath
// ---------------------------------------------------------------------------

func TestBuildPath(t *testing.T) {
	c, _ := New("mystore.com", "tok", nil)
	tests := []struct{ input, want string }{
		{"articles", "/openapi/2025-06/articles"},
		{"/articles", "/openapi/2025-06/articles"},
		{"orders/123", "/openapi/2025-06/orders/123"},
	}
	for _, tt := range tests {
		if got := c.BuildPath(tt.input); got != tt.want {
			t.Errorf("BuildPath(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// GET
// ---------------------------------------------------------------------------

func TestGet_Success(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if got := r.Header.Get("access-token"); got != "test-token-123" {
			t.Errorf("access-token = %q", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"name": "test"})
	})

	var result map[string]string
	err := c.Get(context.Background(), c.BuildPath("shop"), nil, &result)
	if err != nil {
		t.Fatalf("Get() error: %v", err)
	}
	if result["name"] != "test" {
		t.Errorf("result = %v", result)
	}
}

func TestGet_WithParams(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page_size") != "10" {
			t.Errorf("page_size = %q", r.URL.Query().Get("page_size"))
		}
		if r.URL.Query().Get("cursor") != "abc" {
			t.Errorf("cursor = %q", r.URL.Query().Get("cursor"))
		}
		w.WriteHeader(200)
		w.Write([]byte("{}"))
	})

	params := url.Values{}
	params.Set("page_size", "10")
	params.Set("cursor", "abc")
	err := c.Get(context.Background(), c.BuildPath("articles"), params, nil)
	if err != nil {
		t.Fatalf("Get() error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// POST / PUT / PATCH / DELETE
// ---------------------------------------------------------------------------

func TestPost_WithBody(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q", ct)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if _, ok := body["title"]; !ok {
			t.Error("missing 'title' in body")
		}
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]string{"id": "123"})
	})

	var result map[string]string
	err := c.Post(context.Background(), c.BuildPath("articles"),
		map[string]string{"title": "Hello"}, &result)
	if err != nil {
		t.Fatalf("Post() error: %v", err)
	}
	if result["id"] != "123" {
		t.Errorf("result = %v", result)
	}
}

func TestDelete_NoBody(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s", r.Method)
		}
		// delete without body should not set Content-Type
		if ct := r.Header.Get("Content-Type"); ct != "" {
			t.Errorf("Content-Type should be empty, got %q", ct)
		}
		w.WriteHeader(200)
	})

	err := c.Delete(context.Background(), c.BuildPath("articles/123"), nil)
	if err != nil {
		t.Fatalf("Delete() error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Error handling
// ---------------------------------------------------------------------------

func TestError_404(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(map[string]string{"code": "not_found", "message": "not found"})
	})

	err := c.Get(context.Background(), c.BuildPath("articles/999"), nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsNotFound(err) {
		t.Errorf("IsNotFound() = false, want true; err = %v", err)
	}
	if IsRateLimited(err) {
		t.Error("IsRateLimited() should be false")
	}
}

func TestError_401(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		json.NewEncoder(w).Encode(map[string]string{"code": "unauthorized", "message": "bad token"})
	})

	err := c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsUnauthorized(err) {
		t.Error("IsUnauthorized() = false")
	}
}

func TestError_429(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		w.Write([]byte(`{"code":"rate_limited","message":"slow down"}`))
	})

	err := c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsRateLimited(err) {
		t.Error("IsRateLimited() = false")
	}
}

func TestError_500(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte(`{"code":"internal","message":"server error"}`))
	})

	err := c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
	if !IsServerError(err) {
		t.Error("IsServerError() = false")
	}
}

func TestError_NonJSON(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(502)
		w.Write([]byte("<html>Bad Gateway</html>"))
	})

	err := c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	var re *ResponseError
	if !errors.As(err, &re) {
		t.Fatalf("expected *ResponseError, got %T: %v", err, err)
	}
	if re.Code != "unknown" {
		t.Errorf("Code = %q, want %q", re.Code, "unknown")
	}
}

func TestError_WrappedWithErrorsAs(t *testing.T) {
	original := &ResponseError{HTTPStatusCode: 404, Code: "not_found", Message: "gone"}
	wrapped := fmt.Errorf("outer: %w", original)

	if !IsNotFound(wrapped) {
		t.Error("IsNotFound failed on wrapped error")
	}
}

// ---------------------------------------------------------------------------
// Retry
// ---------------------------------------------------------------------------

func TestRetry_429(t *testing.T) {
	var attempts int32
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		if n <= 2 {
			w.WriteHeader(429)
			w.Write([]byte(`{"code":"rate_limited"}`))
			return
		}
		w.WriteHeader(200)
		w.Write([]byte(`{"ok":true}`))
	}, func(cfg *Config) {
		cfg.MaxRetries = 3
		cfg.RetryWaitMin = 1 * time.Millisecond
		cfg.RetryWaitMax = 5 * time.Millisecond
	})

	err := c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
	if err != nil {
		t.Fatalf("expected success after retries, got: %v", err)
	}
	if got := atomic.LoadInt32(&attempts); got != 3 {
		t.Errorf("attempts = %d, want 3", got)
	}
}

func TestRetry_5xx(t *testing.T) {
	var attempts int32
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		if n == 1 {
			w.WriteHeader(503)
			w.Write([]byte(`{"code":"unavailable"}`))
			return
		}
		w.WriteHeader(200)
		w.Write([]byte(`{}`))
	}, func(cfg *Config) {
		cfg.MaxRetries = 2
		cfg.RetryWaitMin = 1 * time.Millisecond
		cfg.RetryWaitMax = 5 * time.Millisecond
	})

	err := c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
	if got := atomic.LoadInt32(&attempts); got != 2 {
		t.Errorf("attempts = %d, want 2", got)
	}
}

func TestRetry_ExhaustedReturnsError(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		w.Write([]byte(`{}`))
	}, func(cfg *Config) {
		cfg.MaxRetries = 2
		cfg.RetryWaitMin = 1 * time.Millisecond
		cfg.RetryWaitMax = 2 * time.Millisecond
	})

	err := c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
	if err == nil {
		t.Fatal("expected error after exhausted retries")
	}
	if !strings.Contains(err.Error(), "max retries") {
		t.Errorf("error = %v, want 'max retries' message", err)
	}
}

func TestRetry_NoRetryOn400(t *testing.T) {
	var attempts int32
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(400)
		w.Write([]byte(`{"code":"bad_request"}`))
	}, func(cfg *Config) {
		cfg.MaxRetries = 3
	})

	_ = c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
	if got := atomic.LoadInt32(&attempts); got != 1 {
		t.Errorf("attempts = %d, want 1 (no retry for 400)", got)
	}
}

func TestRetry_ContextCancellation(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		w.Write([]byte(`{}`))
	}, func(cfg *Config) {
		cfg.MaxRetries = 10
		cfg.RetryWaitMin = 100 * time.Millisecond
		cfg.RetryWaitMax = 200 * time.Millisecond
	})

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := c.Get(ctx, c.BuildPath("shop"), nil, nil)
	if err == nil {
		t.Fatal("expected context error")
	}
}

// ---------------------------------------------------------------------------
// Token refresh
// ---------------------------------------------------------------------------

// mockTokenProvider simulates token refresh for testing.
type mockTokenProvider struct {
	mu           sync.Mutex
	token        string
	refreshCalls int32
	refreshErr   error
}

func (m *mockTokenProvider) Token() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.token
}

func (m *mockTokenProvider) Refresh(_ context.Context) error {
	atomic.AddInt32(&m.refreshCalls, 1)
	if m.refreshErr != nil {
		return m.refreshErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.token = "refreshed-token-" + fmt.Sprintf("%d", atomic.LoadInt32(&m.refreshCalls))
	return nil
}

func TestTokenRefresh_On401(t *testing.T) {
	provider := &mockTokenProvider{token: "expired-token"}

	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		tok := r.Header.Get("access-token")
		if n == 1 && tok == "expired-token" {
			w.WriteHeader(401)
			w.Write([]byte(`{"code":"unauthorized"}`))
			return
		}
		// After refresh, new token should be used.
		if !strings.HasPrefix(tok, "refreshed-token-") {
			t.Errorf("expected refreshed token, got %q", tok)
		}
		w.WriteHeader(200)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	cfg := &Config{
		HTTPClient:    srv.Client(),
		APIVersion:    "2025-06",
		MaxRetries:    1,
		RetryWaitMin:  1 * time.Millisecond,
		RetryWaitMax:  5 * time.Millisecond,
		TokenProvider: provider,
	}

	c, err := New(srv.URL, "", cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	err = c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
	if err != nil {
		t.Fatalf("expected success after token refresh, got: %v", err)
	}
	if rc := atomic.LoadInt32(&provider.refreshCalls); rc != 1 {
		t.Errorf("refreshCalls = %d, want 1", rc)
	}
}

func TestTokenRefresh_OnlyOnce(t *testing.T) {
	provider := &mockTokenProvider{token: "expired"}

	// Always return 401 — refresh should only be called once, then fail.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"code":"unauthorized"}`))
	}))
	defer srv.Close()

	cfg := &Config{
		HTTPClient:    srv.Client(),
		APIVersion:    "2025-06",
		MaxRetries:    3,
		RetryWaitMin:  1 * time.Millisecond,
		RetryWaitMax:  2 * time.Millisecond,
		TokenProvider: provider,
	}
	c, _ := New(srv.URL, "", cfg)
	_ = c.Get(context.Background(), c.BuildPath("shop"), nil, nil)

	if rc := atomic.LoadInt32(&provider.refreshCalls); rc != 1 {
		t.Errorf("refreshCalls = %d, want 1 (should not retry refresh)", rc)
	}
}

func TestTokenRefresh_FailedRefresh_Returns401(t *testing.T) {
	provider := &mockTokenProvider{
		token:      "expired",
		refreshErr: fmt.Errorf("refresh failed"),
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"code":"unauthorized"}`))
	}))
	defer srv.Close()

	cfg := &Config{
		HTTPClient:    srv.Client(),
		APIVersion:    "2025-06",
		MaxRetries:    0,
		RetryWaitMin:  1 * time.Millisecond,
		RetryWaitMax:  2 * time.Millisecond,
		TokenProvider: provider,
	}
	c, _ := New(srv.URL, "", cfg)
	err := c.Get(context.Background(), c.BuildPath("shop"), nil, nil)

	// Should return original 401, not refresh error.
	if !IsUnauthorized(err) {
		t.Errorf("expected 401 error, got: %v", err)
	}
}

func TestStaticToken_NoRefresh(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"code":"unauthorized"}`))
	})
	// No TokenProvider set — should just return 401 directly.
	err := c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
	if !IsUnauthorized(err) {
		t.Errorf("expected unauthorized, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// LocalLocker
// ---------------------------------------------------------------------------

func TestLocalLocker_BasicLockUnlock(t *testing.T) {
	l := NewLocalLocker()
	ctx := context.Background()

	if err := l.Lock(ctx); err != nil {
		t.Fatalf("Lock() error: %v", err)
	}
	if err := l.Unlock(ctx); err != nil {
		t.Fatalf("Unlock() error: %v", err)
	}
}

func TestLocalLocker_ConcurrentAccess(t *testing.T) {
	l := NewLocalLocker()
	ctx := context.Background()
	var counter int32
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = l.Lock(ctx)
			// Critical section — increment should be atomic with lock.
			v := atomic.LoadInt32(&counter)
			time.Sleep(time.Microsecond)
			atomic.StoreInt32(&counter, v+1)
			_ = l.Unlock(ctx)
		}()
	}

	wg.Wait()
	if got := atomic.LoadInt32(&counter); got != 50 {
		t.Errorf("counter = %d, want 50 (data race?)", got)
	}
}

// ---------------------------------------------------------------------------
// MemoryTokenStore
// ---------------------------------------------------------------------------

func TestMemoryTokenStore(t *testing.T) {
	store := NewMemoryTokenStore()
	ctx := context.Background()

	// Initially empty.
	tok, exp, err := store.GetToken(ctx)
	if err != nil {
		t.Fatalf("GetToken() error: %v", err)
	}
	if tok != "" {
		t.Errorf("expected empty token, got %q", tok)
	}

	// Set and get.
	expiry := time.Now().Add(time.Hour)
	if err := store.SetToken(ctx, "my-token", expiry); err != nil {
		t.Fatalf("SetToken() error: %v", err)
	}
	tok, exp, _ = store.GetToken(ctx)
	if tok != "my-token" {
		t.Errorf("token = %q", tok)
	}
	if exp.IsZero() {
		t.Error("expected non-zero expiry")
	}
}

func TestMemoryTokenStore_ConcurrentAccess(t *testing.T) {
	store := NewMemoryTokenStore()
	ctx := context.Background()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func(n int) {
			defer wg.Done()
			_ = store.SetToken(ctx, fmt.Sprintf("token-%d", n), time.Now().Add(time.Hour))
		}(i)
		go func() {
			defer wg.Done()
			_, _, _ = store.GetToken(ctx)
		}()
	}
	wg.Wait()
}

// ---------------------------------------------------------------------------
// Config.Validate
// ---------------------------------------------------------------------------

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Config)
		wantErr bool
	}{
		{"valid default", func(c *Config) {}, false},
		{"negative retries", func(c *Config) { c.MaxRetries = -1 }, true},
		{"zero retry wait min", func(c *Config) { c.RetryWaitMin = 0 }, true},
		{"max < min", func(c *Config) { c.RetryWaitMin = 10 * time.Second; c.RetryWaitMax = 1 * time.Second }, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultConfig()
			tt.modify(cfg)
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// ResponseError
// ---------------------------------------------------------------------------

func TestResponseError_ErrorString(t *testing.T) {
	e := &ResponseError{HTTPStatusCode: 404, Code: "not_found", Message: "thing not found"}
	got := e.Error()
	if !strings.Contains(got, "404") || !strings.Contains(got, "not_found") {
		t.Errorf("Error() = %q", got)
	}
}

// ---------------------------------------------------------------------------
// ParseRetryAfter
// ---------------------------------------------------------------------------

func TestParseRetryAfter(t *testing.T) {
	tests := []struct {
		input string
		want  time.Duration
	}{
		{"", 0},
		{"5", 5 * time.Second},
		{"120", 120 * time.Second},
		{"invalid", 0},
	}
	for _, tt := range tests {
		if got := ParseRetryAfter(tt.input); got != tt.want {
			t.Errorf("ParseRetryAfter(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------------------
// UserAgent
// ---------------------------------------------------------------------------

func TestUserAgent_Header(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		ua := r.Header.Get("User-Agent")
		if !strings.Contains(ua, "shoplazza-go-sdk") {
			t.Errorf("User-Agent = %q", ua)
		}
		w.WriteHeader(200)
		w.Write([]byte("{}"))
	}, func(cfg *Config) {
		cfg.UserAgent = "shoplazza-go-sdk/" + SDKVersion
	})
	_ = c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
}

func TestCustomUserAgent(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != "my-app/1.0" {
			t.Errorf("User-Agent = %q", got)
		}
		w.WriteHeader(200)
		w.Write([]byte("{}"))
	}, func(cfg *Config) {
		cfg.UserAgent = "my-app/1.0"
	})
	_ = c.Get(context.Background(), c.BuildPath("shop"), nil, nil)
}

// ---------------------------------------------------------------------------
// StaticTokenProvider
// ---------------------------------------------------------------------------

func TestStaticTokenProvider(t *testing.T) {
	p := NewStaticTokenProvider("my-tok")
	if got := p.Token(); got != "my-tok" {
		t.Errorf("Token() = %q", got)
	}
	if err := p.Refresh(context.Background()); err == nil {
		t.Error("expected Refresh() to fail for static provider")
	}
}

// ---------------------------------------------------------------------------
// sanitizeURL
// ---------------------------------------------------------------------------

func TestSanitizeURL(t *testing.T) {
	c, _ := New("mystore.com", "tok", nil)

	got := c.sanitizeURL("https://example.com/path?token=secret123&foo=bar")
	if strings.Contains(got, "secret123") {
		t.Errorf("URL still contains secret: %s", got)
	}
	if !strings.Contains(got, "REDACTED") {
		t.Errorf("URL should contain REDACTED: %s", got)
	}
	if !strings.Contains(got, "foo=bar") {
		t.Errorf("non-sensitive param should be preserved: %s", got)
	}
}

// ---------------------------------------------------------------------------
// OAuthTokenProvider with mock server
// ---------------------------------------------------------------------------

func TestOAuthTokenProvider_Refresh(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)

		if body["grant_type"] != "refresh_token" {
			t.Errorf("grant_type = %q", body["grant_type"])
		}
		if body["client_id"] != "test-id" {
			t.Errorf("client_id = %q", body["client_id"])
		}

		w.WriteHeader(200)
		json.NewEncoder(w).Encode(oauthTokenResponse{
			AccessToken:  "new-access-token",
			RefreshToken: "new-refresh-token",
			ExpiresIn:    3600,
		})
	}))
	defer srv.Close()

	provider := NewOAuthTokenProvider(OAuthConfig{
		ClientID:     "test-id",
		ClientSecret: "test-secret",
		RefreshToken: "old-refresh",
		TokenURL:     srv.URL + "/oauth/token",
	})
	provider.SetInitialToken("old-token", 0)

	if err := provider.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh() error: %v", err)
	}
	if got := provider.Token(); got != "new-access-token" {
		t.Errorf("Token() = %q, want %q", got, "new-access-token")
	}
}

func TestOAuthTokenProvider_RefreshFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		w.Write([]byte(`{"error":"invalid_grant"}`))
	}))
	defer srv.Close()

	provider := NewOAuthTokenProvider(OAuthConfig{
		ClientID:     "id",
		ClientSecret: "secret",
		RefreshToken: "bad-refresh",
		TokenURL:     srv.URL + "/oauth/token",
	})

	err := provider.Refresh(context.Background())
	if err == nil {
		t.Fatal("expected error from failed refresh")
	}
}

func TestOAuthTokenProvider_DoubleCheck(t *testing.T) {
	refreshCalled := int32(0)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&refreshCalled, 1)
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(oauthTokenResponse{
			AccessToken: "server-refreshed",
			ExpiresIn:   3600,
		})
	}))
	defer srv.Close()

	store := NewMemoryTokenStore()

	provider := NewOAuthTokenProvider(OAuthConfig{
		ClientID:     "id",
		ClientSecret: "secret",
		RefreshToken: "refresh",
		TokenURL:     srv.URL + "/oauth/token",
		TokenStore:   store,
	})
	provider.SetInitialToken("old-token", time.Hour)

	// First refresh should call the server.
	err := provider.Refresh(context.Background())
	if err != nil {
		t.Fatalf("Refresh() error: %v", err)
	}
	if got := provider.Token(); got != "server-refreshed" {
		t.Errorf("Token() = %q, want %q", got, "server-refreshed")
	}

	// Now store has "server-refreshed" token.
	// Change provider token to simulate a different state.
	provider.mu.Lock()
	provider.accessToken = "stale-token"
	provider.mu.Unlock()

	// Second refresh should find "server-refreshed" in store and skip server call.
	err = provider.Refresh(context.Background())
	if err != nil {
		t.Fatalf("second Refresh() error: %v", err)
	}
	if got := provider.Token(); got != "server-refreshed" {
		t.Errorf("Token() = %q, should be from store", got)
	}
	// Only 1 server call, second was served from store.
	if rc := atomic.LoadInt32(&refreshCalled); rc != 1 {
		t.Errorf("server refresh called %d times, want 1", rc)
	}
}

func TestOAuthTokenProvider_IsTokenExpired(t *testing.T) {
	provider := NewOAuthTokenProvider(OAuthConfig{
		TokenURL: "http://example.com/token",
	})

	// No token — not expired.
	if provider.IsTokenExpired() {
		t.Error("should not be expired with zero time")
	}

	// Set expired token — manually set expiresAt to the past.
	provider.mu.Lock()
	provider.accessToken = "tok"
	provider.expiresAt = time.Now().Add(-1 * time.Hour)
	provider.mu.Unlock()
	if !provider.IsTokenExpired() {
		t.Error("should be expired")
	}

	// Set valid token.
	provider.SetInitialToken("tok", 1*time.Hour)
	if provider.IsTokenExpired() {
		t.Error("should not be expired")
	}
}

// ---------------------------------------------------------------------------
// End-to-end: token refresh with full client
// ---------------------------------------------------------------------------

func TestEndToEnd_TokenRefreshFlow(t *testing.T) {
	refreshCalled := int32(0)

	// Token refresh server
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&refreshCalled, 1)
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(oauthTokenResponse{
			AccessToken: "brand-new-token",
			ExpiresIn:   3600,
		})
	}))
	defer tokenSrv.Close()

	// API server
	var apiAttempts int32
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&apiAttempts, 1)
		tok := r.Header.Get("access-token")

		if n == 1 && tok == "initial-token" {
			w.WriteHeader(401)
			w.Write([]byte(`{"code":"unauthorized"}`))
			return
		}
		if tok != "brand-new-token" {
			t.Errorf("attempt %d: expected brand-new-token, got %q", n, tok)
		}
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer apiSrv.Close()

	provider := NewOAuthTokenProvider(OAuthConfig{
		ClientID:     "cid",
		ClientSecret: "csecret",
		RefreshToken: "rt",
		TokenURL:     tokenSrv.URL + "/oauth/token",
	})
	provider.SetInitialToken("initial-token", time.Hour)

	cfg := &Config{
		HTTPClient:    apiSrv.Client(),
		APIVersion:    "2025-06",
		MaxRetries:    2,
		RetryWaitMin:  1 * time.Millisecond,
		RetryWaitMax:  5 * time.Millisecond,
		TokenProvider: provider,
	}
	c, err := New(apiSrv.URL, "", cfg)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	var result map[string]string
	err = c.Get(context.Background(), c.BuildPath("shop"), nil, &result)
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
	if result["status"] != "ok" {
		t.Errorf("result = %v", result)
	}
	if rc := atomic.LoadInt32(&refreshCalled); rc != 1 {
		t.Errorf("refresh called %d times, want 1", rc)
	}
}
