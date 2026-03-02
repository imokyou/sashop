// examples/03_order_management/main.go
//
// 订单管理示例：列出订单 → 查看详情 → 物流发货 → 取消订单
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/imokyou/sashop"
	"github.com/imokyou/sashop/fulfillment"
	"github.com/imokyou/sashop/order"
)

func main() {
	client, err := shoplazza.New("mystore.myshoplaza.com", "your-access-token")
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// ===============================================
	// 1. 列出最近的订单（分页10条）
	// ===============================================
	resp, err := client.Order.List(ctx, &order.ListRequest{
		PageSize: 10,
		// 可选过滤条件:
		// Status:            "open",
		// FinancialStatus:   "paid",
		// FulfillmentStatus: "unfulfilled",
		// CreatedAtMin:      "2025-01-01T00:00:00Z",
	})
	if err != nil {
		log.Fatalf("获取订单列表失败: %v", err)
	}

	fmt.Printf("📋 最近 %d 个订单:\n", len(resp.Orders))
	for _, o := range resp.Orders {
		fmt.Printf("  #%s | ¥%s | 支付状态: %s | 发货状态: %s\n",
			o.OrderNumber, o.TotalPrice, o.FinancialStatus, o.FulfillmentStatus)
	}

	// ===============================================
	// 2. 查看订单详情（假设我们有一个订单ID）
	// ===============================================
	if len(resp.Orders) == 0 {
		fmt.Println("没有订单，跳过后续操作")
		return
	}
	orderID := resp.Orders[0].ID

	detail, err := client.Order.Get(ctx, orderID)
	if err != nil {
		log.Fatalf("获取订单详情失败: %v", err)
	}
	fmt.Printf("\n📦 订单 #%s 详情:\n", detail.OrderNumber)
	fmt.Printf("   客户: %s\n", detail.Email)
	fmt.Printf("   金额: ¥%s (含税 ¥%s)\n", detail.TotalPrice, detail.TotalTax)
	fmt.Printf("   商品数: %d\n", len(detail.LineItems))
	for _, item := range detail.LineItems {
		fmt.Printf("     - %s × %d = ¥%s\n", item.Title, item.Quantity, item.Price)
	}

	// ===============================================
	// 3. 查看订单交易记录
	// ===============================================
	txns, err := client.Order.ListTransactions(ctx, orderID)
	if err != nil {
		log.Fatalf("获取交易记录失败: %v", err)
	}
	fmt.Printf("\n💳 交易记录 (%d 条):\n", len(txns))
	for _, t := range txns {
		fmt.Printf("   [%s] %s ¥%s via %s\n", t.Status, t.Kind, t.Amount, t.Gateway)
	}

	// ===============================================
	// 4. 为订单创建物流发货
	// ===============================================
	ful, err := client.Fulfillment.Create(ctx, orderID, &fulfillment.Fulfillment{
		TrackingCompany: "顺丰速运",
		TrackingNumber:  "SF1234567890",
		// 可以指定发送哪些商品:
		// LineItems: []fulfillment.Item{{VariantID: "xxx", Quantity: 1}},
	})
	if err != nil {
		// 生产环境中，部分订单可能不能发货（已发货/已取消等）
		fmt.Printf("⚠️  发货失败（可能已发货）: %v\n", err)
	} else {
		fmt.Printf("🚚 发货成功! 物流单号: %s\n", ful.TrackingNumber)
	}

	// ===============================================
	// 5. 获取订单数量
	// ===============================================
	count, err := client.Order.Count(ctx)
	if err != nil {
		log.Fatalf("获取订单数量失败: %v", err)
	}
	fmt.Printf("\n📊 订单总数: %d\n", count)
}
