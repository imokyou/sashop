// examples/09_customer_address/main.go
//
// 客户 + 地址管理示例
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/imokyou/sashop"
	"github.com/imokyou/sashop/customer"
)

func main() {
	client, err := shoplazza.New("mystore.myshoplaza.com", "your-access-token")
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// ===============================================
	// 1. 创建客户
	// ===============================================
	c, err := client.Customer.Create(ctx, &customer.Customer{
		Email:     "alice@example.com",
		FirstName: "Alice",
		LastName:  "Wang",
		Phone:     "+86-13800138000",
		Tags:      "VIP,新用户",
		Note:      "从朋友推荐来的",
	})
	if err != nil {
		log.Fatalf("创建客户失败: %v", err)
	}
	fmt.Printf("✅ 客户创建成功! ID: %s\n", c.ID)

	// ===============================================
	// 2. 为客户添加收货地址
	// ===============================================
	addr, err := client.Customer.CreateAddress(ctx, c.ID, &customer.Address{
		FirstName:   "Alice",
		LastName:    "Wang",
		Address1:    "浦东新区张江高科技园区",
		City:        "上海",
		Province:    "上海",
		Country:     "中国",
		CountryCode: "CN",
		Zip:         "201203",
		Phone:       "+86-13800138000",
	})
	if err != nil {
		log.Fatalf("创建地址失败: %v", err)
	}
	fmt.Printf("📍 收货地址添加成功! ID: %s\n", addr.ID)

	// ===============================================
	// 3. 设为默认地址
	// ===============================================
	_, err = client.Customer.SetDefaultAddress(ctx, c.ID, addr.ID)
	if err != nil {
		log.Fatalf("设置默认地址失败: %v", err)
	}
	fmt.Println("⭐ 已设为默认地址")

	// ===============================================
	// 4. 列出客户的所有地址
	// ===============================================
	addrs, err := client.Customer.ListAddresses(ctx, c.ID)
	if err != nil {
		log.Fatalf("获取地址列表失败: %v", err)
	}
	fmt.Printf("\n📋 客户 %s %s 的地址 (%d 个):\n", c.FirstName, c.LastName, len(addrs))
	for _, a := range addrs {
		isDefault := ""
		if a.Default != nil && *a.Default {
			isDefault = " ⭐默认"
		}
		fmt.Printf("  - %s %s, %s%s\n", a.Address1, a.City, a.Country, isDefault)
	}

	// ===============================================
	// 5. 查看客户数量
	// ===============================================
	count, err := client.Customer.Count(ctx)
	if err != nil {
		log.Fatalf("获取客户数量失败: %v", err)
	}
	fmt.Printf("\n👥 客户总数: %d\n", count)
}
