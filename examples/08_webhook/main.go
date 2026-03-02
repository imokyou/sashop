// examples/08_webhook/main.go
//
// Webhook 管理示例：创建 → 列出 → 删除
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/imokyou/sashop"
	"github.com/imokyou/sashop/webhook"
)

func main() {
	client, err := shoplazza.New("mystore.myshoplaza.com", "your-access-token")
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// ===============================================
	// 1. 创建 Webhook（订单创建事件）
	// ===============================================
	wh, err := client.Webhook.Create(ctx, &webhook.Webhook{
		Topic:   "orders/create",                    // 事件主题
		Address: "https://your-server.com/webhooks", // 回调地址
		Format:  "json",                             // 数据格式
	})
	if err != nil {
		log.Fatalf("创建 Webhook 失败: %v", err)
	}
	fmt.Printf("✅ Webhook 创建成功! ID: %s, Topic: %s\n", wh.ID, wh.Topic)

	// ===============================================
	// 2. 列出所有 Webhooks
	// ===============================================
	webhooks, err := client.Webhook.List(ctx, "", 50)
	if err != nil {
		log.Fatalf("获取 Webhook 列表失败: %v", err)
	}
	fmt.Printf("\n📋 当前 Webhook 列表 (%d 个):\n", len(webhooks))
	for _, w := range webhooks {
		fmt.Printf("  - [%s] %s → %s\n", w.ID, w.Topic, w.Address)
	}

	// ===============================================
	// 3. 查看 Webhook 详情
	// ===============================================
	detail, err := client.Webhook.Get(ctx, wh.ID)
	if err != nil {
		log.Fatalf("获取 Webhook 详情失败: %v", err)
	}
	fmt.Printf("\n🔍 Webhook 详情: Topic=%s, Format=%s\n", detail.Topic, detail.Format)

	// ===============================================
	// 4. 更新 Webhook
	// ===============================================
	updated, err := client.Webhook.Update(ctx, wh.ID, &webhook.Webhook{
		Address: "https://new-server.com/webhooks",
	})
	if err != nil {
		log.Fatalf("更新 Webhook 失败: %v", err)
	}
	fmt.Printf("✏️  Webhook 已更新: %s\n", updated.Address)

	// ===============================================
	// 5. 删除 Webhook
	// ===============================================
	if err := client.Webhook.Delete(ctx, wh.ID); err != nil {
		log.Fatalf("删除 Webhook 失败: %v", err)
	}
	fmt.Println("🗑️  Webhook 已删除")

	// ===============================================
	// 常用 Webhook Topic 列表
	// ===============================================
	fmt.Println("\n📖 常用 Webhook 事件:")
	topics := []string{
		"orders/create",       // 新订单
		"orders/updated",      // 订单更新
		"orders/paid",         // 订单支付
		"orders/cancelled",    // 订单取消
		"products/create",     // 新商品
		"products/update",     // 商品更新
		"products/delete",     // 商品删除
		"customers/create",    // 新客户
		"fulfillments/create", // 新发货
		"refunds/create",      // 新退款
	}
	for _, t := range topics {
		fmt.Printf("  • %s\n", t)
	}
}
