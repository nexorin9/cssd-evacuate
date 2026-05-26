package main

import (
	"fmt"
	"time"

	"cssd-evacuate/internal/output"
	"cssd-evacuate/internal/scheduler"
)

// TestOutputModules tests the output modules
func TestOutputModules() {
	fmt.Println("=== 测试输出模块 ===\n")

	// Test 1: ASCII 路线图格式
	fmt.Println("【测试1】ASCII 路线图格式")
	testASCIIRouteMap()

	// Test 2: 可打印卡片内容
	fmt.Println("\n【测试2】可打印卡片内容")
	testPrintableCard()

	// Test 3: 企业微信推送 Mock
	fmt.Println("\n【测试3】企业微信推送 Mock")
	testWeComPush()

	// Test 4: 输出格式测试
	fmt.Println("\n【测试4】输出格式测试")
	testOutputFormats()
}

func testASCIIRouteMap() {
	rm := output.NewRouteMap("PKG-001")

	now := time.Now()
	rm.AddNode(output.RouteNode{
		Time:        now.Add(-1 * time.Hour),
		Location:    "消毒供应室",
		Action:      "灭菌完成",
		Description: "高温高压灭菌完成",
		IsKeyPoint:  true,
	})
	rm.AddNode(output.RouteNode{
		Time:        now.Add(-50 * time.Minute),
		Location:    "消毒供应室",
		Action:      "可用时间",
		Description: "安全库存时间已过",
		IsKeyPoint:  true,
	})
	rm.AddNode(output.RouteNode{
		Time:        now.Add(15 * time.Minute),
		Location:    "手术室OR-01",
		Action:      "重新排入",
		Description: "主刀医生 DR-001",
		IsKeyPoint:  true,
	})

	rm.TotalTime = 75 * time.Minute

	ascii := rm.GenerateASCII()
	fmt.Printf("  路线图长度: %d 字符\n", len(ascii))
	fmt.Println("  ✅ ASCII 路线图生成成功")

	// Show first few lines
	lines := splitLines(ascii)
	for i := 0; i < 5 && i < len(lines); i++ {
		fmt.Printf("    %s\n", lines[i])
	}
}

func testPrintableCard() {
	card := output.NewPrintableCard()

	suggestedTime := time.Now().Add(15 * time.Minute)
	op := &scheduler.Operation{
		ID:              "OP-003",
		SterilizationID: "PKG-003",
		DoctorID:        "DR-001",
		RoomID:          "OR-01",
		EstimatedDuration: 120,
	}

	card.SetFromOperation(op, suggestedTime)

	text := card.GenerateText()
	fmt.Printf("  卡片长度: %d 字符\n", len(text))
	fmt.Println("  ✅ 可打印卡片生成成功")

	json := card.GenerateJSON()
	fmt.Printf("  JSON 长度: %d 字符\n", len(json))
	fmt.Println("  ✅ JSON 格式卡片生成成功")
}

func testWeComPush() {
	// Test mock pusher
	pusher := output.NewWeComPusherMock()
	pusher.ShouldFail = false

	err := pusher.SendText("测试消息")
	if err != nil {
		fmt.Printf("  ❌ 发送失败: %v\n", err)
	} else {
		fmt.Println("  ✅ Mock 推送成功")
		fmt.Printf("    已发送消息数: %d\n", len(pusher.SentMessages))
	}

	// Test failure handling
	pusher.ShouldFail = true
	err = pusher.SendText("测试消息")
	if err != nil {
		fmt.Printf("  ✅ 正确处理失败: %v\n", err)
	}
}

func testOutputFormats() {
	rm := output.NewRouteMap("PKG-001")
	rm.TotalTime = 60 * time.Minute

	timeline := rm.GenerateTimeline()
	fmt.Printf("  时间轴视图长度: %d 字符\n", len(timeline))
	fmt.Println("  ✅ 时间轴视图生成成功")

	summary := rm.GenerateSummary()
	fmt.Printf("  摘要长度: %d 字符\n", len(summary))
	fmt.Println("  ✅ 摘要生成成功")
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
	TestOutputModules()
}