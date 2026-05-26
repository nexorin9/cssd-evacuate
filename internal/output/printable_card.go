package output

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"cssd-evacuate/internal/scheduler"
)

// PrintableCard represents an emergency evacuation recommendation card
type PrintableCard struct {
	PackageID       string
	RecommendedTime time.Time
	RoomID          string
	DoctorName      string
	Notes           string
	GeneratedAt     time.Time
}

// NewPrintableCard creates a new printable card
func NewPrintableCard() *PrintableCard {
	return &PrintableCard{
		GeneratedAt: time.Now(),
	}
}

// SetFromOperation sets card fields from an operation
func (c *PrintableCard) SetFromOperation(op *scheduler.Operation, suggestedTime time.Time) {
	c.PackageID = op.SterilizationID
	c.RecommendedTime = suggestedTime
	c.RoomID = op.RoomID
	c.DoctorName = op.DoctorID
	c.Notes = fmt.Sprintf("原手术 %s 已取消，请在 %s 前将消毒包 %s 送至手术室 %s",
		op.ID, suggestedTime.Format("15:04"), op.SterilizationID, op.RoomID)
}

// GenerateText generates plain text card for printing
func (c *PrintableCard) GenerateText() string {
	var buf bytes.Buffer

	border := "============================================================"

	buf.WriteString(fmt.Sprintf("%s\n", border))
	buf.WriteString(fmt.Sprintf("  【应急调渡建议卡】 — 消毒包: %s\n", c.PackageID))
	buf.WriteString(fmt.Sprintf("%s\n", border))
	buf.WriteString("\n")

	buf.WriteString(fmt.Sprintf("  建议排入时间: %s\n", c.RecommendedTime.Format("2006-01-02 15:04")))
	buf.WriteString(fmt.Sprintf("  目标手术室:   %s\n", c.RoomID))
	buf.WriteString(fmt.Sprintf("  主刀医生:     %s\n", c.DoctorName))
	buf.WriteString("\n")

	buf.WriteString(fmt.Sprintf("  注意事项:\n"))
	buf.WriteString(fmt.Sprintf("  %s\n", wordWrap(c.Notes, 52)))

	buf.WriteString("\n")
	buf.WriteString(fmt.Sprintf("%s\n", border))
	buf.WriteString(fmt.Sprintf("  生成时间: %s\n", c.GeneratedAt.Format("2006-01-02 15:04:05")))
	buf.WriteString(fmt.Sprintf("  请将此卡交给护士长/手术室协调员\n"))
	buf.WriteString(fmt.Sprintf("%s\n", border))

	return buf.String()
}

// GenerateMarkdown generates markdown format card
func (c *PrintableCard) GenerateMarkdown() string {
	var buf bytes.Buffer

	buf.WriteString(fmt.Sprintf("## 应急调渡建议卡 — %s\n\n", c.PackageID))
	buf.WriteString("| 字段 | 值 |\n")
	buf.WriteString("|------|----|\n")
	buf.WriteString(fmt.Sprintf("| 建议排入时间 | %s |\n", c.RecommendedTime.Format("2006-01-02 15:04")))
	buf.WriteString(fmt.Sprintf("| 目标手术室 | %s |\n", c.RoomID))
	buf.WriteString(fmt.Sprintf("| 主刀医生 | %s |\n", c.DoctorName))
	buf.WriteString(fmt.Sprintf("| 生成时间 | %s |\n", c.GeneratedAt.Format("2006-01-02 15:04:05")))
	buf.WriteString("\n")
	buf.WriteString("### 注意事项\n\n")
	buf.WriteString(fmt.Sprintf("%s\n", c.Notes))
	buf.WriteString("\n---\n")
	buf.WriteString("*请将此卡交给护士长/手术室协调员*\n")

	return buf.String()
}

// GenerateJSON generates JSON format card
func (c *PrintableCard) GenerateJSON() string {
	return fmt.Sprintf(`{
  "package_id": "%s",
  "recommended_time": "%s",
  "room_id": "%s",
  "doctor_name": "%s",
  "notes": "%s",
  "generated_at": "%s"
}`,
		c.PackageID,
		c.RecommendedTime.Format(time.RFC3339),
		c.RoomID,
		c.DoctorName,
		c.Notes,
		c.GeneratedAt.Format(time.RFC3339))
}

// wordWrap wraps text to fit within width
func wordWrap(text string, width int) string {
	var buf bytes.Buffer
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		if len(line) <= width {
			buf.WriteString("  " + line + "\n")
			continue
		}
		words := strings.Split(line, " ")
		var currentLine string
		for _, word := range words {
			if len(currentLine)+len(word)+1 > width {
				buf.WriteString("  " + currentLine + "\n")
				currentLine = word
			} else {
				if currentLine != "" {
					currentLine += " "
				}
				currentLine += word
			}
		}
		if currentLine != "" {
			buf.WriteString("  " + currentLine + "\n")
		}
	}
	return strings.TrimSuffix(buf.String(), "\n")
}

// GenerateCardFromSolution generates a printable card from schedule result
func GenerateCardFromSolution(result *scheduler.ScheduleResult, suggestedTime time.Time) *PrintableCard {
	card := NewPrintableCard()

	if !result.Success || len(result.Operations) == 0 {
		card.Notes = "未找到可行调度方案，请人工协调"
		return card
	}

	// Find rescheduled operation
	for _, op := range result.Operations {
		if op.ActualStart.After(time.Time{}) {
			card.SetFromOperation(&op, suggestedTime)
			return card
		}
	}

	card.Notes = "未找到重新调度的手术"
	return card
}