// examples/04_error_handling/main.go
//
// 错误处理最佳实践：判断错误类型 → 针对性处理
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/imokyou/sashop"
	"github.com/imokyou/sashop/internal/client"
)

func main() {
	c, err := shoplazza.New("mystore.myshoplaza.com", "your-access-token")
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// ===============================================
	// 场景1: 商品不存在 → 404
	// ===============================================
	_, err = c.Product.Get(ctx, "不存在的ID")
	if err != nil {
		if shoplazza.IsNotFound(err) {
			fmt.Println("❌ 商品不存在 (404)")
		} else {
			fmt.Printf("❌ 其他错误: %v\n", err)
		}
	}

	// ===============================================
	// 场景2: Token 过期 → 401
	// ===============================================
	// 如果没有配置 TokenProvider，401 错误会直接返回
	// 如果配置了 TokenProvider，SDK 会自动刷新 Token 并重试
	_, err = c.Shop.Get(ctx)
	if err != nil {
		if shoplazza.IsUnauthorized(err) {
			fmt.Println("🔒 Access Token 已过期或无效")
			fmt.Println("   建议: 使用 WithTokenProvider 开启自动刷新")
		}
	}

	// ===============================================
	// 场景3: 请求频率过高 → 429
	// ===============================================
	// SDK 内置自动重试（默认3次指数退避）
	// 如果重试次数耗尽，仍然会返回 429 错误
	_, err = c.Order.List(ctx, nil)
	if err != nil {
		if shoplazza.IsRateLimited(err) {
			fmt.Println("⏳ 请求频率过高，请稍后重试")
		}
	}

	// ===============================================
	// 场景4: 服务器错误 → 5xx
	// ===============================================
	_, err = c.Customer.List(ctx, "", 10)
	if err != nil {
		if shoplazza.IsServerError(err) {
			fmt.Println("💥 Shoplazza 服务器内部错误，请稍后重试")
		}
	}

	// ===============================================
	// 场景5: 获取详细错误信息
	// ===============================================
	_, err = c.Product.Get(ctx, "invalid")
	if err != nil {
		var respErr *client.ResponseError
		if errors.As(err, &respErr) {
			fmt.Printf("📋 API 错误详情:\n")
			fmt.Printf("   状态码: %d\n", respErr.HTTPStatusCode)
			fmt.Printf("   错误码: %s\n", respErr.Code)
			fmt.Printf("   错误信息: %s\n", respErr.Message)
		}
	}

	fmt.Println("\n✅ 错误处理示例完成")
}
