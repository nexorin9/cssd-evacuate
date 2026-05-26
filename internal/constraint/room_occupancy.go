package constraint

import (
	"fmt"
	"time"

	"cssd-evacuate/internal/scheduler"
)

// RoomOccupancyConstraint ensures no double-booking of operating rooms
type RoomOccupancyConstraint struct {
	rooms map[string]*scheduler.OperatingRoom
}

// NewRoomOccupancyConstraint creates a new room occupancy constraint
func NewRoomOccupancyConstraint(rooms map[string]*scheduler.OperatingRoom) *RoomOccupancyConstraint {
	return &RoomOccupancyConstraint{rooms: rooms}
}

// CanScheduleAt checks if the room is available at given time
func (c *RoomOccupancyConstraint) CanScheduleAt(ts time.Time, op *scheduler.Operation, allOps []scheduler.Operation, packages map[string]*scheduler.SterilizationPackage) bool {
	if op == nil || op.RoomID == "" {
		return false
	}

	room, ok := c.rooms[op.RoomID]
	if !ok {
		return false
	}

	// Check room status - occupied or maintenance rooms are not available for new scheduling
	if room.Status == "occupied" || room.Status == "maintenance" {
		return false
	}

	// Check if proposed time conflicts with any ongoing operation in this room
	duration := time.Duration(op.EstimatedDuration) * time.Minute
	endTime := ts.Add(duration)

	// Check maintenance windows
	for _, window := range room.Maintenance {
		if ts.Before(window.End) && endTime.After(window.Start) {
			return false // conflicts with maintenance window
		}
	}

	// Check against other operations in the same room (that aren't cancelled)
	for _, otherOp := range allOps {
		if otherOp.IsCancelled || otherOp.ID == op.ID {
			continue
		}
		if otherOp.RoomID != op.RoomID {
			continue
		}

		otherEnd := otherOp.ScheduledStart.Add(time.Duration(otherOp.EstimatedDuration) * time.Minute)
		// Check for overlap: proposed time [ts, endTime) overlaps with [otherOp.ScheduledStart, otherEnd)
		if ts.Before(otherEnd) && endTime.After(otherOp.ScheduledStart) {
			return false // conflicts with another operation
		}
	}

	return true
}

// Validate checks all operations have valid room assignments
func (c *RoomOccupancyConstraint) Validate(ops []scheduler.Operation, packages map[string]*scheduler.SterilizationPackage) error {
	// Build a map of room -> list of time windows in use
	roomWindows := make(map[string][]scheduler.TimeWindow)

	for _, op := range ops {
		if op.IsCancelled {
			continue
		}
		endTime := op.ScheduledStart.Add(time.Duration(op.EstimatedDuration) * time.Minute)
		window := scheduler.TimeWindow{
			Start: op.ScheduledStart,
			End:   endTime,
		}
		roomWindows[op.RoomID] = append(roomWindows[op.RoomID], window)
	}

	// Check for overlaps within each room
	for roomID, windows := range roomWindows {
		for i := 0; i < len(windows); i++ {
			for j := i + 1; j < len(windows); j++ {
				if windows[i].Start.Before(windows[j].End) && windows[j].Start.Before(windows[i].End) {
					return fmt.Errorf("room %s has overlapping operations", roomID)
				}
			}
		}
	}

	return nil
}

// Description returns constraint description
func (c *RoomOccupancyConstraint) Description() string {
	return "手术室占用约束（同一手术室同一时间只能有一台手术）"
}