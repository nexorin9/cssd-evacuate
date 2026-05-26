package main

import (
	"fmt"
	"time"

	"cssd-evacuate/internal/scheduler"
)

// GenerateMockSchedule generates mock surgical schedule data
func GenerateMockSchedule() []scheduler.Operation {
	now := time.Now()
	baseTime := time.Date(now.Year(), now.Month(), now.Day(), 8, 0, 0, 0, time.Local)

	operations := []scheduler.Operation{
		{
			ID:                "OP-001",
			SterilizationID:   "PKG-001",
			DoctorID:          "DR-001",
			RoomID:            "OR-01",
			ScheduledStart:    baseTime.Add(1 * time.Hour),
			EstimatedDuration: 120,
			IsCancelled:       false,
		},
		{
			ID:                "OP-002",
			SterilizationID:   "PKG-002",
			DoctorID:          "DR-002",
			RoomID:            "OR-02",
			ScheduledStart:    baseTime.Add(2 * time.Hour),
			EstimatedDuration: 90,
			IsCancelled:       false,
		},
		{
			ID:                "OP-003",
			SterilizationID:   "PKG-003",
			DoctorID:          "DR-001",
			RoomID:            "OR-01",
			ScheduledStart:    baseTime.Add(4 * time.Hour),
			EstimatedDuration: 150,
			IsCancelled:       true,
			CancelledAt:       now.Add(-30 * time.Minute),
		},
		{
			ID:                "OP-004",
			SterilizationID:   "PKG-004",
			DoctorID:          "DR-003",
			RoomID:            "OR-03",
			ScheduledStart:    baseTime.Add(3 * time.Hour),
			EstimatedDuration: 60,
			IsCancelled:       false,
		},
		{
			ID:                "OP-005",
			SterilizationID:   "PKG-005",
			DoctorID:          "DR-002",
			RoomID:            "OR-02",
			ScheduledStart:    baseTime.Add(5 * time.Hour),
			EstimatedDuration: 180,
			IsCancelled:       false,
		},
	}

	return operations
}

// GenerateMockDoctors generates mock doctor data
func GenerateMockDoctors() map[string]*scheduler.Doctor {
	return map[string]*scheduler.Doctor{
		"DR-001": {
			ID:         "DR-001",
			Name:       "张医生",
			Department: "骨科",
			Availability: []scheduler.TimeWindow{
				{Start: time.Date(2026, 5, 26, 8, 0, 0, 0, time.Local), End: time.Date(2026, 5, 26, 18, 0, 0, 0, time.Local)},
			},
			Operations: []string{"OP-001", "OP-003"},
		},
		"DR-002": {
			ID:         "DR-002",
			Name:       "李医生",
			Department: "普外科",
			Availability: []scheduler.TimeWindow{
				{Start: time.Date(2026, 5, 26, 9, 0, 0, 0, time.Local), End: time.Date(2026, 5, 26, 17, 0, 0, 0, time.Local)},
			},
			Operations: []string{"OP-002", "OP-005"},
		},
		"DR-003": {
			ID:         "DR-003",
			Name:       "王医生",
			Department: "神经外科",
			Availability: []scheduler.TimeWindow{
				{Start: time.Date(2026, 5, 26, 8, 0, 0, 0, time.Local), End: time.Date(2026, 5, 26, 16, 0, 0, 0, time.Local)},
			},
			Operations: []string{"OP-004"},
		},
		"DR-004": {
			ID:         "DR-004",
			Name:       "赵医生",
			Department: "心外科",
			Availability: []scheduler.TimeWindow{
				{Start: time.Date(2026, 5, 26, 10, 0, 0, 0, time.Local), End: time.Date(2026, 5, 26, 18, 0, 0, 0, time.Local)},
			},
			Operations: []string{},
		},
	}
}

// GenerateMockRooms generates mock operating room data
func GenerateMockRooms() map[string]*scheduler.OperatingRoom {
	return map[string]*scheduler.OperatingRoom{
		"OR-01": {
			ID:     "OR-01",
			Name:   "手术室1",
			Status: "available",
		},
		"OR-02": {
			ID:     "OR-02",
			Name:   "手术室2",
			Status: "available",
		},
		"OR-03": {
			ID:     "OR-03",
			Name:   "手术室3",
			Status: "occupied",
		},
		"OR-04": {
			ID:     "OR-04",
			Name:   "手术室4",
			Status: "maintenance",
		},
		"OR-05": {
			ID:     "OR-05",
			Name:   "手术室5",
			Status: "available",
		},
	}
}

func main() {
	fmt.Println("=== Mock Schedule Data ===")
	ops := GenerateMockSchedule()
	for _, op := range ops {
		status := "正常"
		if op.IsCancelled {
			status = "已取消"
		}
		fmt.Printf("手术: %s | 消毒包: %s | 医生: %s | 手术室: %s | 时间: %s | 时长: %d分钟 | 状态: %s\n",
			op.ID, op.SterilizationID, op.DoctorID, op.RoomID,
			op.ScheduledStart.Format("15:04"), op.EstimatedDuration, status)
	}

	fmt.Println("\n=== Mock Doctors ===")
	doctors := GenerateMockDoctors()
	for id, doc := range doctors {
		fmt.Printf("医生: %s | 姓名: %s | 科室: %s\n", id, doc.Name, doc.Department)
	}

	fmt.Println("\n=== Mock Rooms ===")
	rooms := GenerateMockRooms()
	for id, room := range rooms {
		statusText := "空闲"
		if room.Status == "occupied" {
			statusText = "占用"
		} else if room.Status == "maintenance" {
			statusText = "维护"
		}
		fmt.Printf("手术室: %s | 名称: %s | 状态: %s\n", id, room.Name, statusText)
	}
}