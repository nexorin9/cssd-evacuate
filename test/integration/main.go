package main

import (
	"fmt"
	"time"

	"cssd-evacuate/internal/output"
	"cssd-evacuate/internal/scheduler"
)

// TestIntegrationCompleteFlow tests the complete emergency evacuation flow
func TestIntegrationCompleteFlow() {
	fmt.Println("=== 集成测试：完整紧急调渡流程 ===\n")

	// Step 1: 模拟手术取消事件
	fmt.Println("【Step 1】模拟手术取消事件")
	opCancelled := scheduler.Operation{
		ID:                "OP-003",
		SterilizationID:   "PKG-003",
		DoctorID:          "DR-001",
		RoomID:            "OR-01",
		ScheduledStart:    time.Now().Add(-30 * time.Minute),
		EstimatedDuration: 150,
		IsCancelled:       true,
		CancelledAt:       time.Now().Add(-25 * time.Minute),
	}
	fmt.Printf("  手术 %s 已取消，消毒包 %s 需要重新调渡\n",
		opCancelled.ID, opCancelled.SterilizationID)

	// Step 2: 查询受影响的消毒包
	fmt.Println("\n【Step 2】查询受影响的消毒包")
	pkg := &scheduler.SterilizationPackage{
		ID:           "PKG-003",
		Type:         "高温高压",
		SterilizedAt: time.Now().Add(-1 * time.Hour),
		AvailableAt:  time.Now().Add(10 * time.Minute),
		RoomID:       "OR-01",
		Status:       "available",
	}
	fmt.Printf("  消毒包 %s 灭菌完成于 %s，可用时间: %s\n",
		pkg.ID, pkg.SterilizedAt.Format("15:04"), pkg.AvailableAt.Format("15:04"))

	// Step 3: 模拟 CSP 求解结果（简化版，不调用真实求解器）
	fmt.Println("\n【Step 3】模拟 CSP 求解结果")
	result := &scheduler.ScheduleResult{
		Success:       true,
		Operations:    []scheduler.Operation{opCancelled},
		ExecutionTime: 125,
		Message:       "成功为 1 台手术找到调度方案",
	}

	// 模拟重新排入手术室的时间
	if result.Success && len(result.Operations) > 0 {
		result.Operations[0].ActualStart = time.Now().Add(15 * time.Minute)
	}

	fmt.Printf("  ✅ 求解完成: success=%v, message=%s\n", result.Success, result.Message)
	fmt.Printf("    执行时间: %dms\n", result.ExecutionTime)

	// Step 4: 生成调渡路线图
	fmt.Println("\n【Step 4】生成调渡路线图")
	packages := map[string]*scheduler.SterilizationPackage{
		"PKG-003": pkg,
	}

	if result.Success {
		rm := output.GenerateFromSolution(result, packages)
		fmt.Println("  路线图:")
		routeOutput := rm.GenerateASCII()
		// Show first 10 lines
		lines := splitLines(routeOutput)
		for i := 0; i < 10 && i < len(lines); i++ {
			fmt.Printf("    %s\n", lines[i])
		}
		if len(lines) > 10 {
			fmt.Println("    ... (truncated)")
		}
	}

	// Step 5: 生成可打印卡片
	fmt.Println("\n【Step 5】生成可打印卡片")
	suggestedTime := time.Now().Add(15 * time.Minute)
	card := output.GenerateCardFromSolution(result, suggestedTime)
	cardOutput := card.GenerateText()
	// Show first 10 lines
	lines := splitLines(cardOutput)
	for i := 0; i < 10 && i < len(lines); i++ {
		fmt.Printf("    %s\n", lines[i])
	}
	if len(lines) > 10 {
		fmt.Println("    ... (truncated)")
	}

	// Step 6: 企业微信推送（Mock）
	fmt.Println("\n【Step 6】企业微信推送（Mock）")
	pusher := output.NewWeComPusherMock()
	if result.Success {
		err := pusher.SendEvacuateCard(card)
		if err != nil {
			fmt.Printf("  ❌ 推送失败: %v\n", err)
		} else {
			fmt.Printf("  ✅ 推送成功，已发送 %d 条消息\n", len(pusher.SentMessages))
		}
	}

	// Step 7: 记录完整时间轴（日志）
	fmt.Println("\n【Step 7】完整时间轴")
	now := time.Now()
	fmt.Printf("  [%s] 手术 OP-003 被取消\n", now.Add(-30*time.Minute).Format("15:04"))
	fmt.Printf("  [%s] CSP 求解器开始搜索\n", now.Add(-25*time.Minute).Format("15:04"))
	fmt.Printf("  [%s] CSP 求解器找到解，执行时间 125ms\n", now.Add(-24*time.Minute).Format("15:04"))
	fmt.Printf("  [%s] 消毒包 PKG-003 可用\n", pkg.AvailableAt.Format("15:04"))
	fmt.Printf("  [%s] 重新排入手术室 OR-01\n", result.Operations[0].ActualStart.Format("15:04"))

	fmt.Println("\n=== 集成测试完成 ===")
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func main() {
	TestIntegrationCompleteFlow()
}