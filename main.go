package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	fmt.Println("CSSD-Evacuate — 消毒包紧急调渡路线规划器")
	fmt.Println("============================================")
	fmt.Println()

	// Check for CLI mode
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "evacuate":
			fmt.Println("紧急调渡模式 (模拟)")
			fmt.Println("请通过 API 或 CLI 工具调用本系统")
			return
		case "version":
			fmt.Println("v0.1.0")
			return
		}
	}

	// Show demo information
	fmt.Println("使用方法:")
	fmt.Println("  golang cli:   go run cmd/cli/main.go evacuate <package_id> <operation_id>")
	fmt.Println("  rest api:     启动 API 服务器处理紧急调度请求")
	fmt.Println()
	fmt.Println("状态: 初始化完成，等待调度请求...")

	// Keep running
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		fmt.Printf("[%s] 系统就绪\n", time.Now().Format("15:04:05"))
	}
}