package constraint

import (
	"fmt"
	"time"

	"cssd-evacuate/internal/scheduler"
)

// DoctorAvailabilityConstraint ensures doctor is available when scheduling
type DoctorAvailabilityConstraint struct {
	doctors map[string]*scheduler.Doctor
}

// NewDoctorAvailabilityConstraint creates a new doctor availability constraint
func NewDoctorAvailabilityConstraint(doctors map[string]*scheduler.Doctor) *DoctorAvailabilityConstraint {
	return &DoctorAvailabilityConstraint{doctors: doctors}
}

// CanScheduleAt checks if the doctor is available at given time
func (c *DoctorAvailabilityConstraint) CanScheduleAt(ts time.Time, op *scheduler.Operation, allOps []scheduler.Operation, packages map[string]*scheduler.SterilizationPackage) bool {
	if op == nil || op.DoctorID == "" {
		return false
	}

	doctor, ok := c.doctors[op.DoctorID]
	if !ok {
		return false
	}

	// Check if the proposed time falls within any of doctor's available windows
	for _, window := range doctor.Availability {
		// Include boundary: start <= ts < end (ts should not be before start, and should be before end)
		if (ts.After(window.Start) || ts.Equal(window.Start)) && ts.Before(window.End) {
			return true
		}
	}
	return false
}

// Validate checks all operations have available doctors
func (c *DoctorAvailabilityConstraint) Validate(ops []scheduler.Operation, packages map[string]*scheduler.SterilizationPackage) error {
	for _, op := range ops {
		if op.IsCancelled {
			continue
		}
		if !c.CanScheduleAt(op.ScheduledStart, &op, ops, packages) {
			return fmt.Errorf("doctor %s not available at %s for operation %s",
				op.DoctorID, op.ScheduledStart.Format(time.RFC3339), op.ID)
		}
	}
	return nil
}

// Description returns constraint description
func (c *DoctorAvailabilityConstraint) Description() string {
	return "医生可用时段约束"
}