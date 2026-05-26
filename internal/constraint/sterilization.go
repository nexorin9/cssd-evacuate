package constraint

import (
	"fmt"
	"time"

	"cssd-evacuate/internal/scheduler"
)

// SterilizationConfig holds configuration for sterilization cycles
type SterilizationConfig struct {
	StandardMinutes int // 高温高压灭菌时长（默认45分钟）
	FastMinutes     int // 快消灭菌时长（默认15分钟）
	SafetyBufferMin int // 安全库存时间（默认10分钟）
}

// DefaultSterilizationConfig returns default sterilization configuration
func DefaultSterilizationConfig() SterilizationConfig {
	return SterilizationConfig{
		StandardMinutes: 45,
		FastMinutes:     15,
		SafetyBufferMin: 10,
	}
}

// SterilizationCycleConstraint ensures sterilization package is ready before scheduling
type SterilizationCycleConstraint struct {
	config SterilizationConfig
}

// NewSterilizationCycleConstraint creates a new sterilization constraint
func NewSterilizationCycleConstraint(config SterilizationConfig) *SterilizationCycleConstraint {
	return &SterilizationCycleConstraint{config: config}
}

// CanScheduleAt checks if the sterilization package is ready at given time
func (c *SterilizationCycleConstraint) CanScheduleAt(ts time.Time, op *scheduler.Operation, allOps []scheduler.Operation, packages map[string]*scheduler.SterilizationPackage) bool {
	pkg, ok := packages[op.SterilizationID]
	if !ok {
		return false
	}

	// Calculate earliest available time
	availableTime := pkg.SterilizedAt.Add(time.Duration(c.config.SafetyBufferMin) * time.Minute)
	return ts.After(availableTime) || ts.Equal(availableTime)
}

// Validate checks all operations have valid sterilization timing
func (c *SterilizationCycleConstraint) Validate(ops []scheduler.Operation, packages map[string]*scheduler.SterilizationPackage) error {
	for _, op := range ops {
		if op.IsCancelled {
			continue
		}
		pkg, ok := packages[op.SterilizationID]
		if !ok {
			return fmt.Errorf("package %s not found for operation %s", op.SterilizationID, op.ID)
		}
		if op.ScheduledStart.Before(pkg.AvailableAt) {
			return fmt.Errorf("operation %s scheduled before package %s available", op.ID, op.SterilizationID)
		}
	}
	return nil
}

// Description returns constraint description
func (c *SterilizationCycleConstraint) Description() string {
	return fmt.Sprintf("灭菌周期约束（标准:%d分钟，快消:%d分钟，安全库存:%d分钟）",
		c.config.StandardMinutes, c.config.FastMinutes, c.config.SafetyBufferMin)
}