// examples/06_token_refresh/main.go
//
// # Token 自动刷新示例
//
// 场景1: 单实例部署（默认本地锁 + 内存存储）
// 场景2: 多实例部署（Redis 分布式锁 + Redis Token 存储）
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/imokyou/sashop"
)

func main() {
	// ===============================================
	// 场景1: 单实例部署（最简用法）
	// ===============================================
	// 当 Access Token 过期时，SDK 会自动:
	//   1. 使用 Refresh Token 获取新的 Access Token
	//   2. 用新 Token 重试原来的请求
	//   3. 对调用者完全透明，感知不到 Token 刷新

	provider := shoplazza.NewOAuthTokenProvider(shoplazza.OAuthConfig{
		ClientID:     "your-client-id",     // 应用的 Client ID
		ClientSecret: "your-client-secret", // 应用的 Client Secret
		RefreshToken: "your-refresh-token", // OAuth 授权获得的 Refresh Token
		TokenURL:     "https://mystore.myshoplaza.com/openapi/2025-06/oauth/token",
	})

	// 如果你已经有一个可用的 Access Token，可以设置初始值避免首次请求触发刷新
	provider.SetInitialToken("your-current-access-token", 2*time.Hour)

	client, err := shoplazza.New(
		"mystore.myshoplaza.com",
		"", // 留空，由 TokenProvider 管理 Token
		shoplazza.WithTokenProvider(provider),
		shoplazza.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
	)
	if err != nil {
		log.Fatal(err)
	}

	// 正常调用即可，Token 刷新完全自动
	shop, err := client.Shop.Get(context.Background())
	if err != nil {
		log.Fatalf("获取店铺失败: %v", err)
	}
	fmt.Printf("🏪 店铺: %s\n", shop.Name)

	// ===============================================
	// 场景2: 多实例部署（使用 Redis 分布式锁）
	// ===============================================
	// 当多个 Pod/实例同时运行时，需要:
	//   - Redis 分布式锁: 确保同一时刻只有一个实例刷新 Token
	//   - Redis Token 存储: 刷新后的 Token 共享给所有实例

	/*
		import "github.com/redis/go-redis/v9"

		rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

		provider := shoplazza.NewOAuthTokenProvider(shoplazza.OAuthConfig{
			ClientID:     "your-client-id",
			ClientSecret: "your-client-secret",
			RefreshToken: "your-refresh-token",
			TokenURL:     "https://mystore.myshoplaza.com/openapi/2025-06/oauth/token",

			// Redis 分布式锁（30秒超时，防止死锁）
			Locker: shoplazza.NewRedisLocker(rdb, "lock:shoplazza:token:mystore", 30*time.Second),

			// Redis Token 存储
			TokenStore: shoplazza.NewRedisTokenStore(rdb, "shoplazza:token:mystore"),
		})
	*/

	// ===============================================
	// RedisClient 接口说明
	// ===============================================
	// SDK 不直接依赖任何 Redis 库，而是定义了一个最小接口:
	//
	//   type RedisClient interface {
	//       SetNX(ctx, key string, value interface{}, expiration time.Duration) (bool, error)
	//       Eval(ctx context.Context, script string, keys []string, args ...interface{}) (interface{}, error)
	//       Get(ctx context.Context, key string) (string, error)
	//       Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	//   }
	//
	// go-redis/v9 的 *redis.Client 天然满足此接口，直接传入即可。
	// 也可以用任何其他 Redis 客户端，只需实现以上4个方法。

	fmt.Println("✅ Token 自动刷新示例完成")
}
