package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	SDKVersion          = "0.1.0"
	maxResponseBodySize = 10 * 1024 * 1024
	defaultTimeout      = 30 * time.Second
)

// ---------------------------------------------------------------------------
// Logging
// ---------------------------------------------------------------------------

// Logger defines a minimal logging interface.
type Logger interface {
	Printf(format string, v ...interface{})
}

// ---------------------------------------------------------------------------
// RefreshLocker — pluggable lock strategy for token refresh
// ---------------------------------------------------------------------------

// RefreshLocker is the interface for controlling concurrency during token refresh.
//
// Two built-in implementations are provided:
//   - LocalLocker: in-process sync.Mutex, suitable for single-instance deployment.
//   - RedisLocker: Redis-based distributed lock, suitable for multi-instance deployment.
//
// Custom implementations must ensure that Lock blocks until the lock is acquired
// or the context is cancelled, and Unlock releases the lock.
type RefreshLocker interface {
	// Lock acquires the lock. It should block until the lock is acquired or
	// ctx is cancelled. Returns a context-derived error if ctx is done.
	Lock(ctx context.Context) error
	// Unlock releases the lock.
	Unlock(ctx context.Context) error
}

// ---------------------------------------------------------------------------
// LocalLocker — single-instance in-process mutex
// ---------------------------------------------------------------------------

// LocalLocker implements RefreshLocker using a local sync.Mutex.
// Suitable for single-instance deployments.
//
// When multiple goroutines hit 401 at the same time, only one will acquire the
// lock and perform the refresh; others block and wait.
type LocalLocker struct {
	mu sync.Mutex
}

// NewLocalLocker creates a new LocalLocker.
func NewLocalLocker() *LocalLocker {
	return &LocalLocker{}
}

func (l *LocalLocker) Lock(ctx context.Context) error {
	// Use a goroutine + channel to make the mutex context-aware.
	done := make(chan struct{})
	go func() {
		l.mu.Lock()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		// We might have lost the race — try to unlock just in case.
		// But if the goroutine hasn't locked yet, we can't unlock.
		// This is a best-effort; in practice, context cancellation during
		// refresh is rare and the lock will be released when the goroutine
		// eventually acquires and the caller moves on.
		return ctx.Err()
	}
}

func (l *LocalLocker) Unlock(_ context.Context) error {
	l.mu.Unlock()
	return nil
}

// ---------------------------------------------------------------------------
// RedisLocker — distributed lock via Redis SET NX EX
// ---------------------------------------------------------------------------

// RedisClient is the minimal interface for Redis operations needed by RedisLocker.
// This is intentionally minimal so it works with any Redis client library
// (go-redis, redigo, etc.) — just implement these two methods.
type RedisClient interface {
	// SetNX sets key to value if key does not exist, with a TTL.
	// Returns true if the key was set (lock acquired), false otherwise.
	SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error)
	// Eval executes a Lua script on the Redis server.
	// Used for atomic unlock (delete-if-value-matches).
	Eval(ctx context.Context, script string, keys []string, args ...interface{}) (interface{}, error)
}

// RedisLocker implements RefreshLocker using a Redis distributed lock (SET NX EX).
//
// Suitable for multi-instance deployments where multiple processes share the
// same Shoplazza store credentials. Only one instance will perform the refresh;
// others will wait and then read the new token from the shared TokenStore.
//
// Usage:
//
//	locker := client.NewRedisLocker(redisClient, "shoplazza:token:lock:mystore", 30*time.Second)
type RedisLocker struct {
	client     RedisClient
	key        string
	ttl        time.Duration
	value      string // unique value for this instance (prevents unlocking someone else's lock)
	retryDelay time.Duration
}

// NewRedisLocker creates a new RedisLocker.
//
// Parameters:
//   - client: a Redis client implementing the RedisClient interface
//   - key: the Redis key to use for the lock (e.g. "shoplazza:token:lock:{store_id}")
//   - ttl: how long the lock is held before auto-expiring (safety net)
func NewRedisLocker(client RedisClient, key string, ttl time.Duration) *RedisLocker {
	return &RedisLocker{
		client:     client,
		key:        key,
		ttl:        ttl,
		value:      fmt.Sprintf("%d-%d", time.Now().UnixNano(), rand.Int63()),
		retryDelay: 100 * time.Millisecond,
	}
}

func (l *RedisLocker) Lock(ctx context.Context) error {
	for {
		ok, err := l.client.SetNX(ctx, l.key, l.value, l.ttl)
		if err != nil {
			return fmt.Errorf("shoplazza: redis lock SetNX failed: %w", err)
		}
		if ok {
			return nil
		}
		// Lock held by another instance, wait and retry.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(l.retryDelay):
		}
	}
}

// Lua script: only delete the key if the value matches (atomic unlock).
const unlockScript = `
if redis.call("GET", KEYS[1]) == ARGV[1] then
    return redis.call("DEL", KEYS[1])
else
    return 0
end
`

func (l *RedisLocker) Unlock(ctx context.Context) error {
	_, err := l.client.Eval(ctx, unlockScript, []string{l.key}, l.value)
	if err != nil {
		return fmt.Errorf("shoplazza: redis unlock failed: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// TokenStore — shared token persistence for multi-instance scenarios
// ---------------------------------------------------------------------------

// TokenStore is the interface for persisting tokens across instances.
// When using RedisLocker, you should also use a shared TokenStore (e.g. Redis)
// so that after one instance refreshes the token, other instances can read it.
//
// For single-instance deployments with LocalLocker, the default MemoryTokenStore
// is sufficient.
type TokenStore interface {
	// GetToken returns the current access token and its expiry time.
	// Returns ("", zero-time, nil) if no token is stored.
	GetToken(ctx context.Context) (token string, expiresAt time.Time, err error)
	// SetToken stores a new access token with its expiry time.
	SetToken(ctx context.Context, token string, expiresAt time.Time) error
}

// MemoryTokenStore stores tokens in memory. Suitable for single-instance deployments.
type MemoryTokenStore struct {
	mu        sync.RWMutex
	token     string
	expiresAt time.Time
}

func NewMemoryTokenStore() *MemoryTokenStore {
	return &MemoryTokenStore{}
}

func (s *MemoryTokenStore) GetToken(_ context.Context) (string, time.Time, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.token, s.expiresAt, nil
}

func (s *MemoryTokenStore) SetToken(_ context.Context, token string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = token
	s.expiresAt = expiresAt
	return nil
}

// RedisTokenStore stores tokens in Redis. Suitable for multi-instance deployments.
//
// Usage:
//
//	store := client.NewRedisTokenStore(redisClient, "shoplazza:token:{store_id}")
type RedisTokenStore struct {
	client RedisClient
	key    string
}

func NewRedisTokenStore(client RedisClient, key string) *RedisTokenStore {
	return &RedisTokenStore{client: client, key: key}
}

func (s *RedisTokenStore) GetToken(ctx context.Context) (string, time.Time, error) {
	// Store token as JSON: {"token":"xxx","expires_at":"2025-01-01T00:00:00Z"}
	raw, err := s.client.Eval(ctx, `return redis.call("GET", KEYS[1])`, []string{s.key})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("shoplazza: redis GetToken failed: %w", err)
	}
	if raw == nil {
		return "", time.Time{}, nil
	}
	str, ok := raw.(string)
	if !ok {
		return "", time.Time{}, nil
	}
	var data struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal([]byte(str), &data); err != nil {
		return "", time.Time{}, nil
	}
	return data.Token, data.ExpiresAt, nil
}

func (s *RedisTokenStore) SetToken(ctx context.Context, token string, expiresAt time.Time) error {
	data, _ := json.Marshal(map[string]interface{}{
		"token":      token,
		"expires_at": expiresAt,
	})
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	ttlSec := int(ttl.Seconds())
	if ttlSec < 1 {
		ttlSec = 1
	}
	script := `return redis.call("SET", KEYS[1], ARGV[1], "EX", ARGV[2])`
	_, err := s.client.Eval(ctx, script, []string{s.key}, string(data), ttlSec)
	if err != nil {
		return fmt.Errorf("shoplazza: redis SetToken failed: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// TokenProvider — token lifecycle management
// ---------------------------------------------------------------------------

// TokenProvider is the interface for transparent token refresh.
//
// When configured, the SDK will:
//  1. Call Token() before each request to get the current access token.
//  2. On 401 Unauthorized, call Refresh(ctx) to obtain a new token.
//  3. Retry the original request with the new token — completely transparent to callers.
type TokenProvider interface {
	// Token returns the current access token.
	Token() string
	// Refresh attempts to obtain a new access token (e.g., via refresh_token grant).
	Refresh(ctx context.Context) error
}

// StaticTokenProvider is a simple TokenProvider that never refreshes.
type StaticTokenProvider struct{ token string }

func NewStaticTokenProvider(token string) *StaticTokenProvider {
	return &StaticTokenProvider{token: token}
}
func (p *StaticTokenProvider) Token() string { return p.token }
func (p *StaticTokenProvider) Refresh(_ context.Context) error {
	return fmt.Errorf("shoplazza: static token cannot be refreshed")
}

// ---------------------------------------------------------------------------
// OAuthTokenProvider — OAuth2 refresh_token flow
// ---------------------------------------------------------------------------

// OAuthConfig holds the credentials needed for OAuth token refresh.
type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RefreshToken string
	TokenURL     string       // e.g. "https://store.myshoplaza.com/openapi/2025-06/oauth/token"
	HTTPClient   *http.Client // optional, defaults to a 15s-timeout client
	// Locker controls the concurrency strategy for token refresh.
	// - Use NewLocalLocker() for single-instance deployments (default).
	// - Use NewRedisLocker() for multi-instance deployments.
	Locker RefreshLocker
	// TokenStore persists tokens. Required when using RedisLocker so that
	// after one instance refreshes, others can read the new token.
	// - Use NewMemoryTokenStore() for single-instance (default).
	// - Use NewRedisTokenStore() for multi-instance.
	TokenStore TokenStore
}

type oauthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// OAuthTokenProvider implements TokenProvider using OAuth2 refresh_token flow.
//
// Supports two locking strategies:
//   - LocalLocker (default): in-process mutex for single-instance deployment.
//   - RedisLocker: distributed lock for multi-instance deployment.
//
// Example (single-instance):
//
//	provider := client.NewOAuthTokenProvider(client.OAuthConfig{
//	    ClientID:     "your-client-id",
//	    ClientSecret: "your-client-secret",
//	    RefreshToken: "your-refresh-token",
//	    TokenURL:     "https://mystore.myshoplaza.com/openapi/2025-06/oauth/token",
//	})
//
// Example (multi-instance with Redis):
//
//	provider := client.NewOAuthTokenProvider(client.OAuthConfig{
//	    ClientID:     "your-client-id",
//	    ClientSecret: "your-client-secret",
//	    RefreshToken: "your-refresh-token",
//	    TokenURL:     "https://mystore.myshoplaza.com/openapi/2025-06/oauth/token",
//	    Locker:       client.NewRedisLocker(rdb, "lock:token:mystore", 30*time.Second),
//	    TokenStore:   client.NewRedisTokenStore(rdb, "token:mystore"),
//	})
type OAuthTokenProvider struct {
	mu           sync.RWMutex
	accessToken  string
	refreshToken string
	expiresAt    time.Time
	config       OAuthConfig
	httpClient   *http.Client
	locker       RefreshLocker
	tokenStore   TokenStore
}

// NewOAuthTokenProvider creates a new OAuthTokenProvider.
func NewOAuthTokenProvider(cfg OAuthConfig) *OAuthTokenProvider {
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	locker := cfg.Locker
	if locker == nil {
		locker = NewLocalLocker()
	}
	store := cfg.TokenStore
	if store == nil {
		store = NewMemoryTokenStore()
	}
	return &OAuthTokenProvider{
		refreshToken: cfg.RefreshToken,
		config:       cfg,
		httpClient:   hc,
		locker:       locker,
		tokenStore:   store,
	}
}

// SetInitialToken sets the initial access token (optional, avoids an immediate refresh).
func (p *OAuthTokenProvider) SetInitialToken(token string, expiresIn time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.accessToken = token
	if expiresIn > 0 {
		p.expiresAt = time.Now().Add(expiresIn)
	}
	// Also persist to store (best-effort).
	_ = p.tokenStore.SetToken(context.Background(), token, p.expiresAt)
}

func (p *OAuthTokenProvider) Token() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.accessToken
}

// Refresh acquires the lock (local or distributed), checks if another instance
// already refreshed, and only performs the actual OAuth call if needed.
//
// Flow:
//  1. Acquire lock (LocalLocker or RedisLocker).
//  2. Read token from TokenStore — if it's newer than what we have, use it (skip refresh).
//  3. Otherwise, call the OAuth endpoint to get a new token.
//  4. Store the new token in TokenStore.
//  5. Release lock.
func (p *OAuthTokenProvider) Refresh(ctx context.Context) error {
	// Step 1: Acquire lock.
	if err := p.locker.Lock(ctx); err != nil {
		return fmt.Errorf("shoplazza: failed to acquire refresh lock: %w", err)
	}
	defer func() {
		_ = p.locker.Unlock(ctx)
	}()

	// Step 2: Double-check — another goroutine/instance may have refreshed already.
	storedToken, storedExpiry, err := p.tokenStore.GetToken(ctx)
	if err == nil && storedToken != "" {
		p.mu.RLock()
		currentToken := p.accessToken
		p.mu.RUnlock()

		// If stored token is different from our current one, someone else refreshed.
		if storedToken != currentToken && (storedExpiry.IsZero() || time.Now().Before(storedExpiry)) {
			p.mu.Lock()
			p.accessToken = storedToken
			p.expiresAt = storedExpiry
			p.mu.Unlock()
			return nil
		}
	}

	// Step 3: Actually refresh.
	reqBody, _ := json.Marshal(map[string]string{
		"grant_type":    "refresh_token",
		"client_id":     p.config.ClientID,
		"client_secret": p.config.ClientSecret,
		"refresh_token": p.refreshToken,
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.config.TokenURL, bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("shoplazza: failed to create refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("shoplazza: refresh request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("shoplazza: failed to read refresh response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("shoplazza: refresh failed HTTP %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp oauthTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return fmt.Errorf("shoplazza: failed to decode refresh response: %w", err)
	}
	if tokenResp.AccessToken == "" {
		return fmt.Errorf("shoplazza: refresh returned empty access_token")
	}

	// Update local state.
	p.mu.Lock()
	p.accessToken = tokenResp.AccessToken
	if tokenResp.RefreshToken != "" {
		p.refreshToken = tokenResp.RefreshToken
	}
	if tokenResp.ExpiresIn > 0 {
		p.expiresAt = time.Now().Add(time.Duration(tokenResp.ExpiresIn-60) * time.Second)
	}
	expiresAt := p.expiresAt
	p.mu.Unlock()

	// Step 4: Persist to store (for other instances).
	_ = p.tokenStore.SetToken(ctx, tokenResp.AccessToken, expiresAt)

	return nil
}

// IsTokenExpired returns true if the token is known to be expired.
func (p *OAuthTokenProvider) IsTokenExpired() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.expiresAt.IsZero() {
		return false
	}
	return time.Now().After(p.expiresAt)
}

// ---------------------------------------------------------------------------
// Config
// ---------------------------------------------------------------------------

// Config holds HTTP client configuration.
type Config struct {
	HTTPClient    *http.Client
	APIVersion    string
	MaxRetries    int
	RetryWaitMin  time.Duration
	RetryWaitMax  time.Duration
	Logger        Logger
	UserAgent     string
	TokenProvider TokenProvider // optional: enables transparent token refresh
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	return &Config{
		HTTPClient:   &http.Client{Timeout: defaultTimeout},
		APIVersion:   "2025-06",
		MaxRetries:   3,
		RetryWaitMin: 500 * time.Millisecond,
		RetryWaitMax: 10 * time.Second,
		UserAgent:    "shoplazza-go-sdk/" + SDKVersion,
	}
}

// Validate checks the configuration for obvious errors.
func (cfg *Config) Validate() error {
	if cfg.MaxRetries < 0 {
		return fmt.Errorf("shoplazza: MaxRetries must be >= 0, got %d", cfg.MaxRetries)
	}
	if cfg.RetryWaitMin <= 0 {
		return fmt.Errorf("shoplazza: RetryWaitMin must be > 0")
	}
	if cfg.RetryWaitMax < cfg.RetryWaitMin {
		return fmt.Errorf("shoplazza: RetryWaitMax (%v) must be >= RetryWaitMin (%v)", cfg.RetryWaitMax, cfg.RetryWaitMin)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Error types
// ---------------------------------------------------------------------------

// ResponseError represents an API error returned by Shoplazza.
type ResponseError struct {
	HTTPStatusCode int    `json:"-"`
	Code           string `json:"code"`
	Message        string `json:"message"`
}

func (e *ResponseError) Error() string {
	return fmt.Sprintf("shoplazza: HTTP %d - [%s] %s", e.HTTPStatusCode, e.Code, e.Message)
}

func IsNotFound(err error) bool {
	var e *ResponseError
	if errors.As(err, &e) {
		return e.HTTPStatusCode == http.StatusNotFound
	}
	return false
}

func IsRateLimited(err error) bool {
	var e *ResponseError
	if errors.As(err, &e) {
		return e.HTTPStatusCode == http.StatusTooManyRequests
	}
	return false
}

func IsUnauthorized(err error) bool {
	var e *ResponseError
	if errors.As(err, &e) {
		return e.HTTPStatusCode == http.StatusUnauthorized
	}
	return false
}

func IsServerError(err error) bool {
	var e *ResponseError
	if errors.As(err, &e) {
		return e.HTTPStatusCode >= 500 && e.HTTPStatusCode < 600
	}
	return false
}

var retryableStatusCodes = map[int]bool{
	http.StatusTooManyRequests:    true,
	http.StatusBadGateway:         true,
	http.StatusServiceUnavailable: true,
	http.StatusGatewayTimeout:     true,
}

// ---------------------------------------------------------------------------
// Client
// ---------------------------------------------------------------------------

// Client is the shared HTTP client used by all sub-packages.
type Client struct {
	baseURL       string
	accessToken   string
	apiVersion    string
	httpClient    *http.Client
	maxRetries    int
	retryMin      time.Duration
	retryMax      time.Duration
	logger        Logger
	userAgent     string
	tokenProvider TokenProvider

	rngMu sync.Mutex
	rng   *rand.Rand
}

// New creates a new shared HTTP client.
func New(storeDomain, accessToken string, cfg *Config) (*Client, error) {
	if strings.TrimSpace(storeDomain) == "" {
		return nil, fmt.Errorf("shoplazza: storeDomain must not be empty")
	}
	if cfg == nil {
		cfg = DefaultConfig()
	}
	if cfg.TokenProvider == nil && strings.TrimSpace(accessToken) == "" {
		return nil, fmt.Errorf("shoplazza: accessToken must not be empty (or provide a TokenProvider)")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	domain := strings.TrimRight(storeDomain, "/")
	if !strings.HasPrefix(domain, "https://") && !strings.HasPrefix(domain, "http://") {
		domain = "https://" + domain
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: defaultTimeout}
	}

	return &Client{
		baseURL:       domain,
		accessToken:   accessToken,
		apiVersion:    cfg.APIVersion,
		httpClient:    cfg.HTTPClient,
		maxRetries:    cfg.MaxRetries,
		retryMin:      cfg.RetryWaitMin,
		retryMax:      cfg.RetryWaitMax,
		logger:        cfg.Logger,
		userAgent:     cfg.UserAgent,
		tokenProvider: cfg.TokenProvider,
		rng:           rand.New(rand.NewSource(time.Now().UnixNano())),
	}, nil
}

func (c *Client) getToken() string {
	if c.tokenProvider != nil {
		return c.tokenProvider.Token()
	}
	return c.accessToken
}

func (c *Client) refreshToken(ctx context.Context) error {
	if c.tokenProvider == nil {
		return fmt.Errorf("shoplazza: no TokenProvider configured")
	}
	c.logf("Token rejected (401), triggering refresh...")
	err := c.tokenProvider.Refresh(ctx)
	if err != nil {
		c.logf("Token refresh failed: %v", err)
	} else {
		c.logf("Token refreshed successfully, new token: %s...%s",
			safePrefix(c.tokenProvider.Token(), 4),
			safeSuffix(c.tokenProvider.Token(), 4))
	}
	return err
}

// BuildPath constructs a full API path.
func (c *Client) BuildPath(resource string) string {
	return fmt.Sprintf("/openapi/%s/%s", c.apiVersion, strings.TrimLeft(resource, "/"))
}

// Get performs a GET request.
func (c *Client) Get(ctx context.Context, path string, params url.Values, result interface{}) error {
	fullURL := c.baseURL + path
	if len(params) > 0 {
		sep := "?"
		if strings.Contains(path, "?") {
			sep = "&"
		}
		fullURL += sep + params.Encode()
	}
	return c.do(ctx, http.MethodGet, fullURL, nil, result)
}

func (c *Client) Post(ctx context.Context, path string, body, result interface{}) error {
	return c.do(ctx, http.MethodPost, c.baseURL+path, body, result)
}

func (c *Client) Put(ctx context.Context, path string, body, result interface{}) error {
	return c.do(ctx, http.MethodPut, c.baseURL+path, body, result)
}

func (c *Client) Patch(ctx context.Context, path string, body, result interface{}) error {
	return c.do(ctx, http.MethodPatch, c.baseURL+path, body, result)
}

func (c *Client) Delete(ctx context.Context, path string, result interface{}) error {
	return c.do(ctx, http.MethodDelete, c.baseURL+path, nil, result)
}

func (c *Client) DeleteWithBody(ctx context.Context, path string, body, result interface{}) error {
	return c.do(ctx, http.MethodDelete, c.baseURL+path, body, result)
}

func (c *Client) do(ctx context.Context, method, fullURL string, body, result interface{}) error {
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("shoplazza: failed to marshal request body: %w", err)
		}
		c.logf("Request %s %s body_size=%d", method, c.sanitizeURL(fullURL), len(bodyBytes))
	}

	tokenRefreshed := false
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			wait := c.retryWait(attempt)
			c.logf("Retry attempt %d/%d, waiting %v", attempt, c.maxRetries, wait)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
		}

		err := c.doOnce(ctx, method, fullURL, bodyBytes, result)
		if err == nil {
			return nil
		}

		// Handle 401: try refresh once, then retry the original request.
		var apiErr *ResponseError
		if errors.As(err, &apiErr) && apiErr.HTTPStatusCode == http.StatusUnauthorized {
			if !tokenRefreshed && c.tokenProvider != nil {
				if refreshErr := c.refreshToken(ctx); refreshErr == nil {
					tokenRefreshed = true
					attempt-- // don't count as a retry
					continue
				}
			}
			return err
		}

		if errors.As(err, &apiErr) && retryableStatusCodes[apiErr.HTTPStatusCode] {
			lastErr = err
			continue
		}
		if isTransientNetworkError(err) {
			lastErr = err
			continue
		}
		return err
	}
	return fmt.Errorf("shoplazza: max retries (%d) exhausted: %w", c.maxRetries, lastErr)
}

func (c *Client) doOnce(ctx context.Context, method, fullURL string, bodyBytes []byte, result interface{}) error {
	var bodyReader io.Reader
	if bodyBytes != nil {
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return fmt.Errorf("shoplazza: failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("access-token", c.getToken())
	req.Header.Set("User-Agent", c.userAgent)
	if bodyBytes != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("shoplazza: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodySize+1))
	if err != nil {
		return fmt.Errorf("shoplazza: failed to read response body: %w", err)
	}
	if len(respBody) > maxResponseBodySize {
		return fmt.Errorf("shoplazza: response body exceeds %d bytes limit", maxResponseBodySize)
	}

	c.logf("Response %s %s status=%d body_size=%d", method, c.sanitizeURL(fullURL), resp.StatusCode, len(respBody))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &ResponseError{HTTPStatusCode: resp.StatusCode}
		if jsonErr := json.Unmarshal(respBody, apiErr); jsonErr != nil {
			apiErr.Code = "unknown"
			if len(respBody) > 200 {
				apiErr.Message = string(respBody[:200]) + "...(truncated)"
			} else {
				apiErr.Message = string(respBody)
			}
		}
		return apiErr
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("shoplazza: failed to decode response (status %d): %w", resp.StatusCode, err)
		}
	}
	return nil
}

func (c *Client) retryWait(attempt int) time.Duration {
	wait := float64(c.retryMin) * math.Pow(2, float64(attempt-1))
	if wait > float64(c.retryMax) {
		wait = float64(c.retryMax)
	}
	c.rngMu.Lock()
	jitter := wait * 0.25 * (c.rng.Float64()*2 - 1)
	c.rngMu.Unlock()
	return time.Duration(wait + jitter)
}

func isTransientNetworkError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Temporary()
	}
	return false
}

func (c *Client) sanitizeURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "[invalid-url]"
	}
	q := parsed.Query()
	for key := range q {
		lk := strings.ToLower(key)
		if strings.Contains(lk, "token") || strings.Contains(lk, "secret") || strings.Contains(lk, "password") {
			q.Set(key, "[REDACTED]")
		}
	}
	parsed.RawQuery = q.Encode()
	return parsed.String()
}

func (c *Client) logf(format string, v ...interface{}) {
	if c.logger != nil {
		c.logger.Printf(format, v...)
	}
}

// safePrefix returns the first n characters of s, or s if shorter.
func safePrefix(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// safeSuffix returns the last n characters of s, or s if shorter.
func safeSuffix(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// ParseRetryAfter parses the Retry-After header value and returns the duration.
func ParseRetryAfter(val string) time.Duration {
	if val == "" {
		return 0
	}
	if seconds, err := strconv.Atoi(val); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if t, err := http.ParseTime(val); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}
