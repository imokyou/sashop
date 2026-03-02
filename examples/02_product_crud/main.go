// examples/02_product_crud/main.go
//
// 商品 CRUD 完整示例：创建 → 查询 → 更新 → 删除
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/imokyou/sashop"
	"github.com/imokyou/sashop/product"
)

func main() {
	client, err := shoplazza.New("mystore.myshoplaza.com", "your-access-token")
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// ===============================================
	// 1. 创建商品
	// ===============================================
	newProduct, err := client.Product.Create(ctx, &product.Product{
		Title:    "超级好用的蓝牙耳机",
		BodyHTML: "<p>降噪效果拉满，续航40小时</p>",
		Vendor:   "TechBrand",
		Tags:     "耳机,蓝牙,降噪",
	})
	if err != nil {
		log.Fatalf("创建商品失败: %v", err)
	}
	fmt.Printf("✅ 商品创建成功! ID: %s\n", newProduct.ID)

	// ===============================================
	// 2. 查询商品详情
	// ===============================================
	p, err := client.Product.Get(ctx, newProduct.ID)
	if err != nil {
		log.Fatalf("查询商品失败: %v", err)
	}
	fmt.Printf("📦 商品详情: %s, 厂商: %s\n", p.Title, p.Vendor)

	// ===============================================
	// 3. 更新商品
	// ===============================================
	updated, err := client.Product.Update(ctx, newProduct.ID, &product.Product{
		Title: "【限时特价】超级好用的蓝牙耳机",
		Tags:  "耳机,蓝牙,降噪,特价",
	})
	if err != nil {
		log.Fatalf("更新商品失败: %v", err)
	}
	fmt.Printf("✏️  商品已更新: %s\n", updated.Title)

	// ===============================================
	// 4. 获取商品数量
	// ===============================================
	count, err := client.Product.Count(ctx)
	if err != nil {
		log.Fatalf("获取商品计数失败: %v", err)
	}
	fmt.Printf("📊 商品总数: %d\n", count)

	// ===============================================
	// 5. 获取变体列表
	// ===============================================
	variants, err := client.Product.ListVariants(ctx, newProduct.ID, "", 10)
	if err != nil {
		log.Fatalf("获取变体失败: %v", err)
	}
	fmt.Printf("🎨 变体数量: %d\n", len(variants))
	for _, v := range variants {
		fmt.Printf("   - %s: ¥%s\n", v.Title, v.Price)
	}

	// ===============================================
	// 6. 删除商品
	// ===============================================
	if err := client.Product.Delete(ctx, newProduct.ID); err != nil {
		log.Fatalf("删除商品失败: %v", err)
	}
	fmt.Println("🗑️  商品已删除")
}
