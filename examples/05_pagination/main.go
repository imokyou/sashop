// examples/05_pagination/main.go
//
// 分页遍历示例：使用游标分页遍历所有商品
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
	// 方法1: 手动游标分页
	// ===============================================
	fmt.Println("📄 手动游标分页遍历所有商品:")

	cursor := ""
	pageSize := 20
	totalCount := 0
	pageNum := 1

	for {
		resp, err := client.Product.List(ctx, &product.ListRequest{
			PageSize: pageSize,
			Cursor:   cursor,
		})
		if err != nil {
			log.Fatalf("获取商品列表失败: %v", err)
		}

		// 处理当前页的商品
		for _, p := range resp.Products {
			totalCount++
			fmt.Printf("  [第%d页] #%d %s\n", pageNum, totalCount, p.Title)
		}

		// 如果没有下一页游标 或 返回数量 < pageSize，说明是最后一页
		if resp.Cursor == "" || len(resp.Products) < pageSize {
			break
		}

		cursor = resp.Cursor
		pageNum++
	}
	fmt.Printf("✅ 共遍历 %d 个商品\n\n", totalCount)

	// ===============================================
	// 方法2: 封装成迭代器函数（推荐）
	// ===============================================
	fmt.Println("📄 使用迭代器遍历所有订单:")

	count := 0
	err = forEachOrder(ctx, client, func(o interface{}) {
		count++
		// 在这里处理每个订单
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("✅ 共遍历 %d 个订单\n", count)
}

// forEachOrder 遍历所有订单的迭代器（示意代码）
func forEachOrder(ctx context.Context, c *shoplazza.Client, fn func(interface{})) error {
	cursor := ""
	for {
		resp, err := c.Order.List(ctx, nil)
		if err != nil {
			return err
		}
		for _, o := range resp.Orders {
			fn(o)
		}
		if resp.Cursor == "" || len(resp.Orders) == 0 {
			break
		}
		cursor = resp.Cursor
		_ = cursor // 在实际使用中传入下一次请求
		break      // 示例中只遍历第一页
	}
	return nil
}
