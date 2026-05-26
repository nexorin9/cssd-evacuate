package constraint

import (
	"fmt"
	"time"

	"cssd-evacuate/internal/scheduler"
)

// CascadeDelayConfig holds configuration for cascade delay thresholds
type CascadeDelayConfig struct {
	MaxDelayMinutes int // 最大允许推迟时间（默认30分钟）
}

// DefaultCascadeDelayConfig returns default cascade delay configuration
func DefaultCascadeDelayConfig() CascadeDelayConfig {
	return CascadeDelayConfig{
		MaxDelayMinutes: 30,
	}
}

// CascadeDelayConstraint ensures cascade delays don't exceed threshold
type CascadeDelayConstraint struct {
	config CascadeDelayConfig
}

// NewCascadeDelayConstraint creates a new cascade delay constraint
func NewCascadeDelayConstraint(config CascadeDelayConfig) *CascadeDelayConstraint {
	return &CascadeDelayConstraint{config: config}
}

// CalculateCascadeImpact calculates the cascade impact of delaying an operation
func (c *CascadeDelayConstraint) CalculateCascadeImpact(op *scheduler.Operation, allOps []scheduler.Operation) time.Duration {
	if op == nil || op.IsCancelled {
		return 0
	}

	var maxDelay time.Duration

	for _, otherOp := range allOps {
		if otherOp.ID == op.ID || otherOp.IsCancelled {
			continue
		}

		// If the other operation is scheduled after this one and uses same doctor or room
		if otherOp.ScheduledStart.After(op.ScheduledStart) {
			// Check if they share resources (doctor or room)
			sharesResource := otherOp.DoctorID == op.DoctorID || otherOp.RoomID == op.RoomID
			if sharesResource {
				delay := otherOp.ScheduledStart.Sub(op.ScheduledStart)
				if delay > maxDelay {
					maxDelay = delay
				}
			}
		}
	}

	return maxDelay
}

// CanScheduleAt checks if scheduling this operation would cause excessive cascade delay
func (c *CascadeDelayConstraint) CanScheduleAt(ts time.Time, op *scheduler.Operation, allOps []scheduler.Operation, packages map[string]*scheduler.SterilizationPackage) bool {
	// Create a temporary operation with the proposed time
	tempOp := *op
	tempOp.ScheduledStart = ts

	// Calculate cascade impact
	delay := c.CalculateCascadeImpact(&tempOp, allOps)
	maxDelay := time.Duration(c.config.MaxDelayMinutes) * time.Minute

	return delay <= maxDelay
}

// ValidateCascade validates cascade delay for all operations
func (c *CascadeDelayConstraint) ValidateCascade(ops []scheduler.Operation) error {
	for _, op := range ops {
		if op.IsCancelled {
			continue
		}
		delay := c.CalculateCascadeImpact(&op, ops)
		maxDelay := time.Duration(c.config.MaxDelayMinutes) * time.Minute
		if delay > maxDelay {
			return fmt.Errorf("operation %s causes cascade delay of %v (max: %v)",
				op.ID, delay.Round(time.Minute), maxDelay)
		}
	}
	return nil
}

// Validate implements the Constraint interface
func (c *CascadeDelayConstraint) Validate(ops []scheduler.Operation, packages map[string]*scheduler.SterilizationPackage) error {
	return c.ValidateCascade(ops)
}

// Description returns constraint description
func (c *CascadeDelayConstraint) Description() string {
	return fmt.Sprintf("连锁推迟约束（最大允许推迟:%d分钟）", c.config.MaxDelayMinutes)
}