package scheduler

import (
	"context"
	"fmt"
	"sort"
	"time"
)

// Solver implements CSP (Constraint Satisfaction Problem) solving for scheduling
type Solver struct {
	constraints []Constraint
	timeout     time.Duration
}

// NewSolver creates a new CSP solver
func NewSolver(constraints []Constraint, timeout time.Duration) *Solver {
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &Solver{
		constraints: constraints,
		timeout:     timeout,
	}
}

// Solve finds a valid schedule for the given operations
func (s *Solver) Solve(ops []Operation, packages map[string]*SterilizationPackage) (*ScheduleResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	result := &ScheduleResult{
		Operations: make([]Operation, len(ops)),
	}

	startTime := time.Now()

	// Copy operations
	for i := range ops {
		result.Operations[i] = ops[i]
	}

	// Find cancelled operations that need rescheduling
	var toReschedule []int
	for i, op := range result.Operations {
		if op.IsCancelled {
			toReschedule = append(toReschedule, i)
		}
	}

	if len(toReschedule) == 0 {
		result.Success = true
		result.Message = "没有需要重新调度的手术"
		result.ExecutionTime = time.Since(startTime).Milliseconds()
		return result, nil
	}

	// Solve using backtracking with forward checking
	solved := make(map[int]bool)
	found := s.backtrack(ctx, result.Operations, packages, toReschedule, solved, startTime)

	if !found {
		result.Success = false
		result.Message = "无法找到满足所有约束的调度方案"
		result.ExecutionTime = time.Since(startTime).Milliseconds()
		return result, nil
	}

	result.Success = true
	result.Message = fmt.Sprintf("成功为 %d 台手术找到调度方案", len(toReschedule))
	result.ExecutionTime = time.Since(startTime).Milliseconds()

	return result, nil
}

// backtrack performs backtracking search with forward checking
func (s *Solver) backtrack(ctx context.Context, ops []Operation, packages map[string]*SterilizationPackage, toReschedule []int, solved map[int]bool, startTime time.Time) bool {
	// Check timeout
	select {
	case <-ctx.Done():
		return false
	default:
	}

	// All solved
	if len(solved) == len(toReschedule) {
		return true
	}

	// Find first unsolved operation
	var currIdx int
	for _, idx := range toReschedule {
		if !solved[idx] {
			currIdx = idx
			break
		}
	}

	// Try each time slot
	candidateSlots := s.findCandidateSlots(ops[currIdx], ops, packages)

	for _, slot := range candidateSlots {
		// Create temporary operation with new time
		tempOp := ops[currIdx]
		tempOp.ScheduledStart = slot

		// Forward check: verify constraints with proposed time
		if s.forwardCheck(tempOp, ops, packages) {
			ops[currIdx].ScheduledStart = slot
			solved[currIdx] = true

			if s.backtrack(ctx, ops, packages, toReschedule, solved, startTime) {
				return true
			}

			delete(solved, currIdx)
		}
	}

	return false
}

// findCandidateSlots finds candidate time slots for an operation
func (s *Solver) findCandidateSlots(op Operation, allOps []Operation, packages map[string]*SterilizationPackage) []time.Time {
	var slots []time.Time

	// Get package available time
	pkg, ok := packages[op.SterilizationID]
	if !ok {
		return slots
	}

	// Start from package available time
	baseTime := pkg.AvailableAt
	if baseTime.Before(time.Now()) {
		baseTime = time.Now()
	}

	// Round to next 15-minute interval
	minute := baseTime.Minute()
	roundedMinute := (minute/15 + 1) * 15
	baseTime = baseTime.Truncate(time.Hour).Add(time.Duration(roundedMinute%60) * time.Minute)

	// Search slots for next 4 hours, every 15 minutes
	for i := 0; i < 16; i++ {
		slot := baseTime.Add(time.Duration(i*15) * time.Minute)
		slots = append(slots, slot)
	}

	return slots
}

// forwardCheck validates constraints with proposed operation time
func (s *Solver) forwardCheck(op Operation, allOps []Operation, packages map[string]*SterilizationPackage) bool {
	for _, c := range s.constraints {
		if !c.CanScheduleAt(op.ScheduledStart, &op, allOps, packages) {
			return false
		}
	}
	return true
}

// ValidateAll validates all operations against all constraints
func (s *Solver) ValidateAll(ops []Operation, packages map[string]*SterilizationPackage) error {
	for _, c := range s.constraints {
		if err := c.Validate(ops, packages); err != nil {
			return err
		}
	}
	return nil
}

// SolveSimple solves a simple scheduling problem (single operation)
func (s *Solver) SolveSimple(op *Operation, packages map[string]*SterilizationPackage) (time.Time, bool) {
	candidateSlots := s.findCandidateSlots(*op, []Operation{*op}, packages)

	for _, slot := range candidateSlots {
		tempOp := *op
		tempOp.ScheduledStart = slot
		if s.forwardCheck(tempOp, []Operation{*op}, packages) {
			return slot, true
		}
	}

	return time.Time{}, false
}

// FindEarliestSlot finds the earliest valid time slot for an operation
func (s *Solver) FindEarliestSlot(op *Operation, packages map[string]*SterilizationPackage) (time.Time, bool) {
	slots := s.findCandidateSlots(*op, []Operation{*op}, packages)
	for _, slot := range slots {
		tempOp := *op
		tempOp.ScheduledStart = slot
		if s.forwardCheck(tempOp, []Operation{*op}, packages) {
			return slot, true
		}
	}
	return time.Time{}, false
}

// GetViolations returns list of constraint violations for an operation
func (s *Solver) GetViolations(op *Operation, allOps []Operation, packages map[string]*SterilizationPackage) []string {
	var violations []string

	for _, c := range s.constraints {
		if !c.CanScheduleAt(op.ScheduledStart, op, allOps, packages) {
			violations = append(violations, c.Description())
		}
	}

	return violations
}

// SortOperations sorts operations by scheduled start time
func SortOperations(ops []Operation) {
	sort.Slice(ops, func(i, j int) bool {
		return ops[i].ScheduledStart.Before(ops[j].ScheduledStart)
	})
}