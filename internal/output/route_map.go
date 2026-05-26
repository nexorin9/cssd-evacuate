package output

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"cssd-evacuate/internal/scheduler"
)

// RouteNode represents a node in the evacuation route
type RouteNode struct {
	Time        time.Time
	Location    string
	Action      string
	Description string
	IsKeyPoint  bool // 关键节点（如灭菌完成、重排入手术室）
}

// RouteMap represents an evacuation route map
type RouteMap struct {
	PackageID   string
	Nodes       []RouteNode
	TotalTime   time.Duration
	ResultText  string
}

// NewRouteMap creates a new route map
func NewRouteMap(packageID string) *RouteMap {
	return &RouteMap{
		PackageID: packageID,
		Nodes:    make([]RouteNode, 0),
	}
}

// AddNode adds a node to the route
func (r *RouteMap) AddNode(node RouteNode) {
	r.Nodes = append(r.Nodes, node)
}

// GenerateASCII generates ASCII art route map
func (r *RouteMap) GenerateASCII() string {
	var buf bytes.Buffer

	buf.WriteString("============================================================\n")
	buf.WriteString(fmt.Sprintf("  消毒包紧急调渡路线图 — %s\n", r.PackageID))
	buf.WriteString("============================================================\n\n")

	if len(r.Nodes) == 0 {
		buf.WriteString("  (无路线数据)\n")
		return buf.String()
	}

	// Time axis header
	buf.WriteString("  时间          地点            操作              说明\n")
	buf.WriteString("  ------------------------------------------------------------\n")

	for i, node := range r.Nodes {
		timeStr := node.Time.Format("15:04")
		prefix := "  "
		if node.IsKeyPoint {
			prefix = "● "
		} else {
			prefix = "○ "
		}

		location := padRight(node.Location, 14)
		action := padRight(node.Action, 16)
		desc := node.Description

		buf.WriteString(fmt.Sprintf("%s%s %s %s %s\n", prefix, timeStr, location, action, desc))

		// Draw connecting line between nodes
		if i < len(r.Nodes)-1 {
			buf.WriteString("  |\n")
		}
	}

	buf.WriteString("  ------------------------------------------------------------\n")
	buf.WriteString(fmt.Sprintf("  总耗时: %s\n", r.TotalTime.Round(time.Minute)))
	buf.WriteString("============================================================\n")

	return buf.String()
}

// GenerateTimeline generates a timeline view
func (r *RouteMap) GenerateTimeline() string {
	var buf bytes.Buffer

	buf.WriteString("【消毒包调渡时间轴】\n")
	buf.WriteString("------------------------------------------------------------\n")

	for i, node := range r.Nodes {
		timeStr := node.Time.Format("15:04")
		bullet := "●"
		if !node.IsKeyPoint {
			bullet = "○"
		}
		buf.WriteString(fmt.Sprintf("%s %s | %s | %s\n", bullet, timeStr, node.Action, node.Description))
		if i < len(r.Nodes)-1 {
			buf.WriteString("  |\n")
		}
	}

	buf.WriteString("------------------------------------------------------------\n")
	return buf.String()
}

// GenerateSummary generates a summary of the route
func (r *RouteMap) GenerateSummary() string {
	var buf bytes.Buffer

	keyPoints := 0
	for _, n := range r.Nodes {
		if n.IsKeyPoint {
			keyPoints++
		}
	}

	buf.WriteString(fmt.Sprintf("消毒包 %s 调渡路线概要：\n", r.PackageID))
	buf.WriteString(fmt.Sprintf("- 关键节点: %d 个\n", keyPoints))
	buf.WriteString(fmt.Sprintf("- 总节点数: %d 个\n", len(r.Nodes)))
	buf.WriteString(fmt.Sprintf("- 总耗时: %s\n", r.TotalTime.Round(time.Minute)))

	return buf.String()
}

// GenerateFromSolution generates route map from schedule result
func GenerateFromSolution(result *scheduler.ScheduleResult, packages map[string]*scheduler.SterilizationPackage) *RouteMap {
	rm := NewRouteMap("")

	if !result.Success || len(result.Operations) == 0 {
		rm.ResultText = "未找到可行调度方案"
		return rm
	}

	// Find the rescheduled operation
	var rescheduledOp *scheduler.Operation
	for _, op := range result.Operations {
		if op.ActualStart.After(time.Time{}) {
			rescheduledOp = &op
			break
		}
	}

	if rescheduledOp == nil {
		rm.ResultText = "无重新调度的手术"
		return rm
	}

	pkg, ok := packages[rescheduledOp.SterilizationID]
	if !ok {
		rm.ResultText = "未找到消毒包信息"
		return rm
	}

	// Build route nodes
	// 1. 灭菌完成
	rm.AddNode(RouteNode{
		Time:        pkg.SterilizedAt,
		Location:    "消毒供应室",
		Action:      "灭菌完成",
		Description: fmt.Sprintf("消毒包 %s 灭菌完成，等待安全库存时间", pkg.ID),
		IsKeyPoint:  true,
	})

	// 2. 可用时间
	rm.AddNode(RouteNode{
		Time:        pkg.AvailableAt,
		Location:    "消毒供应室",
		Action:      "可用时间",
		Description: "安全库存时间已过，消毒包可投入使用",
		IsKeyPoint:  true,
	})

	// 3. 重新排入手术
	rm.AddNode(RouteNode{
		Time:        rescheduledOp.ActualStart,
		Location:    fmt.Sprintf("手术室%s", rescheduledOp.RoomID),
		Action:      "重新排入",
		Description: fmt.Sprintf("主刀医生 %s，预计时长 %d 分钟",
			rescheduledOp.DoctorID, rescheduledOp.EstimatedDuration),
		IsKeyPoint:  true,
	})

	// Calculate total time
	rm.TotalTime = rescheduledOp.ActualStart.Sub(pkg.SterilizedAt)
	rm.ResultText = "调度成功"

	return rm
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	return s + strings.Repeat(" ", width-len(s))
}