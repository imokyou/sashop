// Package shoplazza provides an enterprise-grade Go SDK for the Shoplazza Admin API v2025-06.
//
// Each API module is organized as a separate sub-package under github.com/imokyou/sashop/{module}.
// The Client struct aggregates all services and provides unified access.
//
// Usage:
//
//	client, err := shoplazza.New("mystore.myshoplaza.com", "your-access-token")
//	shop, err := client.Shop.Get(ctx)
//	products, err := client.Product.List(ctx, nil)
package shoplazza

import (
	"log"
	"net/http"
	"time"

	"github.com/imokyou/sashop/analysis"
	"github.com/imokyou/sashop/article"
	"github.com/imokyou/sashop/billing"
	"github.com/imokyou/sashop/blog"
	"github.com/imokyou/sashop/coupon"
	"github.com/imokyou/sashop/customer"
	"github.com/imokyou/sashop/custompage"
	"github.com/imokyou/sashop/discount"
	"github.com/imokyou/sashop/filecenter"
	"github.com/imokyou/sashop/fulfillment"
	"github.com/imokyou/sashop/giftcard"
	"github.com/imokyou/sashop/internal/client"
	"github.com/imokyou/sashop/inventory"
	"github.com/imokyou/sashop/oauth"
	"github.com/imokyou/sashop/order"
	"github.com/imokyou/sashop/payment"
	"github.com/imokyou/sashop/product"
	"github.com/imokyou/sashop/redirect"
	"github.com/imokyou/sashop/shop"
	"github.com/imokyou/sashop/theme"
	"github.com/imokyou/sashop/tracking"
	"github.com/imokyou/sashop/webhook"
)

// Client provides access to all Shoplazza Admin API services.
type Client struct {
	// Online Store
	Article    *article.Service
	Blog       *blog.Service
	CustomPage *custompage.Service
	OAuth      *oauth.Service
	Theme      *theme.Service
	Redirect   *redirect.Service

	// Marketing
	Coupon   *coupon.Service
	Discount *discount.Service

	// Customer
	Customer *customer.Service

	// Data Analysis
	Analysis *analysis.Service

	// File
	File *filecenter.Service

	// Fulfillment
	Fulfillment *fulfillment.Service

	// Gift Card
	GiftCard *giftcard.Service

	// Inventory
	Inventory *inventory.Service

	// Order
	Order *order.Service

	// Product
	Product *product.Service

	// Shop
	Shop *shop.Service

	// Billing
	Billing *billing.Service

	// Payment
	Payment *payment.Service

	// Tracking & Shipping
	Tracking *tracking.Service

	// Webhook
	Webhook *webhook.Service
}

// Option configures the Client.
type Option func(*client.Config)

// WithHTTPClient sets a custom http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *client.Config) { c.HTTPClient = hc }
}

// WithAPIVersion sets the API version (default: "2025-06").
func WithAPIVersion(v string) Option {
	return func(c *client.Config) { c.APIVersion = v }
}

// WithMaxRetries sets the maximum number of retries for rate-limited requests.
func WithMaxRetries(n int) Option {
	return func(c *client.Config) { c.MaxRetries = n }
}

// WithRetryWait sets the min and max wait durations for retries.
func WithRetryWait(min, max time.Duration) Option {
	return func(c *client.Config) {
		c.RetryWaitMin = min
		c.RetryWaitMax = max
	}
}

// WithLogger sets a logger for debug output.
func WithLogger(l *log.Logger) Option {
	return func(c *client.Config) { c.Logger = l }
}

// WithUserAgent sets a custom User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *client.Config) { c.UserAgent = ua }
}

// WithTokenProvider enables transparent token auto-refresh.
//
// When configured, the SDK will automatically refresh the access token
// on 401 Unauthorized responses and retry the request — completely transparent
// to the caller.
//
// Use NewOAuthTokenProvider to create a provider that handles Shoplazza OAuth
// refresh_token flow.
func WithTokenProvider(tp TokenProvider) Option {
	return func(c *client.Config) { c.TokenProvider = tp }
}

// Re-export token types for API users.
type (
	// TokenProvider is the interface for transparent token refresh.
	TokenProvider = client.TokenProvider
	// OAuthTokenProvider implements TokenProvider using OAuth2 refresh_token flow.
	OAuthTokenProvider = client.OAuthTokenProvider
	// OAuthConfig holds the credentials needed for OAuth token refresh.
	OAuthConfig = client.OAuthConfig
	// RefreshLocker is the interface for controlling concurrency during token refresh.
	RefreshLocker = client.RefreshLocker
	// LocalLocker implements RefreshLocker using a local sync.Mutex (single-instance).
	LocalLocker = client.LocalLocker
	// RedisLocker implements RefreshLocker using Redis distributed lock (multi-instance).
	RedisLocker = client.RedisLocker
	// RedisClient is the minimal interface for Redis operations needed by RedisLocker/RedisTokenStore.
	RedisClient = client.RedisClient
	// TokenStore is the interface for persisting tokens across instances.
	TokenStore = client.TokenStore
	// MemoryTokenStore stores tokens in memory (single-instance).
	MemoryTokenStore = client.MemoryTokenStore
	// RedisTokenStore stores tokens in Redis (multi-instance).
	RedisTokenStore = client.RedisTokenStore
)

// NewOAuthTokenProvider creates a new OAuth token provider for automatic token refresh.
//
// Single-instance example (default LocalLocker + MemoryTokenStore):
//
//	provider := shoplazza.NewOAuthTokenProvider(shoplazza.OAuthConfig{
//	    ClientID:     "your-client-id",
//	    ClientSecret: "your-client-secret",
//	    RefreshToken: "your-refresh-token",
//	    TokenURL:     "https://mystore.myshoplaza.com/openapi/2025-06/oauth/token",
//	})
//
// Multi-instance example (RedisLocker + RedisTokenStore):
//
//	provider := shoplazza.NewOAuthTokenProvider(shoplazza.OAuthConfig{
//	    ClientID:     "your-client-id",
//	    ClientSecret: "your-client-secret",
//	    RefreshToken: "your-refresh-token",
//	    TokenURL:     "https://mystore.myshoplaza.com/openapi/2025-06/oauth/token",
//	    Locker:       shoplazza.NewRedisLocker(rdb, "lock:token:mystore", 30*time.Second),
//	    TokenStore:   shoplazza.NewRedisTokenStore(rdb, "token:mystore"),
//	})
var (
	NewOAuthTokenProvider = client.NewOAuthTokenProvider
	NewLocalLocker        = client.NewLocalLocker
	NewRedisLocker        = client.NewRedisLocker
	NewMemoryTokenStore   = client.NewMemoryTokenStore
	NewRedisTokenStore    = client.NewRedisTokenStore
)

// New creates a new Shoplazza API client.
// Returns an error if storeDomain or accessToken is empty, or if options are invalid.
func New(storeDomain, accessToken string, opts ...Option) (*Client, error) {
	cfg := client.DefaultConfig()
	for _, o := range opts {
		o(cfg)
	}
	c, err := client.New(storeDomain, accessToken, cfg)
	if err != nil {
		return nil, err
	}

	return &Client{
		Article:     &article.Service{Client: c},
		Blog:        &blog.Service{Client: c},
		CustomPage:  &custompage.Service{Client: c},
		OAuth:       &oauth.Service{Client: c},
		Theme:       &theme.Service{Client: c},
		Redirect:    &redirect.Service{Client: c},
		Coupon:      &coupon.Service{Client: c},
		Discount:    &discount.Service{Client: c},
		Customer:    &customer.Service{Client: c},
		Analysis:    &analysis.Service{Client: c},
		File:        &filecenter.Service{Client: c},
		Fulfillment: &fulfillment.Service{Client: c},
		GiftCard:    &giftcard.Service{Client: c},
		Inventory:   &inventory.Service{Client: c},
		Order:       &order.Service{Client: c},
		Product:     &product.Service{Client: c},
		Shop:        &shop.Service{Client: c},
		Billing:     &billing.Service{Client: c},
		Payment:     &payment.Service{Client: c},
		Tracking:    &tracking.Service{Client: c},
		Webhook:     &webhook.Service{Client: c},
	}, nil
}

// MustNew is like New but panics on error. Use only in init() or tests.
func MustNew(storeDomain, accessToken string, opts ...Option) *Client {
	c, err := New(storeDomain, accessToken, opts...)
	if err != nil {
		panic(err)
	}
	return c
}

// Re-export error helpers from internal/client for convenience.
var (
	// IsNotFound returns true if the error is a 404.
	IsNotFound = client.IsNotFound
	// IsRateLimited returns true if the error is a 429.
	IsRateLimited = client.IsRateLimited
	// IsUnauthorized returns true if the error is a 401.
	IsUnauthorized = client.IsUnauthorized
	// IsServerError returns true if the error is a 5xx server error.
	IsServerError = client.IsServerError
)
