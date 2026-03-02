// examples/01_quickstart/main.go
//
// 最基础的使用示例：创建客户端 → 获取店铺信息 → 列出商品
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/imokyou/sashop"
	"github.com/imokyou/sashop/product"
)

func main() {
	// ===============================================
	// 第1步：创建客户端
	// ===============================================
	// 参数1: 你的店铺域名（不带 https://）
	// 参数2: 你的 Access Token（在 Shoplazza 后台 → 应用 → 获取）
	client, err := shoplazza.New("mystore.myshoplaza.com", "your-access-token")
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	ctx := context.Background()

	// ===============================================
	// 第2步：获取店铺信息
	// ===============================================
	shop, err := client.Shop.Get(ctx)
	if err != nil {
		log.Fatalf("获取店铺失败: %v", err)
	}
	fmt.Printf("🏪 店铺名称: %s\n", shop.Name)
	fmt.Printf("🌐 域名: %s\n", shop.Domain)
	fmt.Printf("💰 货币: %s\n", shop.Currency)

	// ===============================================
	// 第3步：列出商品（分页）
	// ===============================================
	resp, err := client.Product.List(ctx, &product.ListRequest{PageSize: 5})
	if err != nil {
		log.Fatalf("获取商品列表失败: %v", err)
	}

	fmt.Printf("\n📦 商品列表（共显示 %d 个）:\n", len(resp.Products))
	for i, p := range resp.Products {
		fmt.Printf("  %d. %s (ID: %s)\n", i+1, p.Title, p.ID)
	}

	// 如果有下一页，打印游标
	if resp.Cursor != "" {
		fmt.Printf("\n📄 下一页游标: %s\n", resp.Cursor)
	}
}
