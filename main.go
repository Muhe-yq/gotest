package main

import (
	"fmt"
	"sync"

	"github.com/Muhe-yq/gotest/products"
	"github.com/Muhe-yq/gotest/users"
)

func main() {
	fmt.Println("Starting services...")

	// 使用 WaitGroup 等待所有服务启动
	var wg sync.WaitGroup

	// 启动用户服务（端口 8081）
	wg.Add(1)
	go func() {
		defer wg.Done()
		users.StartUserService("8081")
	}()

	// 启动产品服务（端口 8082）
	wg.Add(1)
	go func() {
		defer wg.Done()
		products.StartProductService("8082")
	}()

	// 等待所有服务启动
	wg.Wait()
}
