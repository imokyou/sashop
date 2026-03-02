// examples/07_advanced_config/main.go
//
// 高级配置示例：自定义 HTTP Client、重试策略、日志、User-Agent
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/imokyou/sashop"
)

func main() {
	// ===============================================
	// 创建自定义日志器
	// ===============================================
	logger := log.New(os.Stdout, "[SHOPLAZZA] ", log.LstdFlags|log.Lshortfile)

	// ===============================================
	// 创建自定义 HTTP Client（支持代理、TLS 等）
	// ===============================================
	httpClient := &http.Client{
		Timeout: 60 * time.Second,
		// 可以自定义 Transport 来配置代理:
		// Transport: &http.Transport{
		//     Proxy: http.ProxyFromEnvironment,
		//     TLSClientConfig: &tls.Config{...},
		// },
	}

	// ===============================================
	// 使用所有可用的配置项
	// ===============================================
	client, err := shoplazza.New(
		"mystore.myshoplaza.com",
		"your-access-token",

		// 自定义 HTTP 客户端
		shoplazza.WithHTTPClient(httpClient),

		// API 版本（默认 "2025-06"）
		shoplazza.WithAPIVersion("2025-06"),

		// 最大重试次数（默认3次）
		// 对 429 和 5xx 错误自动重试
		shoplazza.WithMaxRetries(5),

		// 重试等待时间范围（指数退避 + 随机抖动）
		// 默认: min=1s, max=30s
		shoplazza.WithRetryWait(500*time.Millisecond, 60*time.Second),

		// 自定义 User-Agent
		shoplazza.WithUserAgent("MyApp/1.0 (contact@myapp.com)"),

		// 日志（调试用，会打印请求和响应信息）
		shoplazza.WithLogger(logger),
	)
	if err != nil {
		log.Fatal(err)
	}

	// 正常使用
	shop, err := client.Shop.Get(context.Background())
	if err != nil {
		log.Fatalf("获取店铺失败: %v", err)
	}
	fmt.Printf("🏪 店铺: %s\n", shop.Name)
}
