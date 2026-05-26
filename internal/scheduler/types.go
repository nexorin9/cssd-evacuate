package scheduler

import "time"

// TimeWindow represents a time range with start and end
type TimeWindow struct {
	Start time.Time
	End   time.Time
}

// Operation represents a surgical operation record
type Operation struct {
	ID                string    // 手术ID
	SterilizationID   string    // 消毒包ID
	DoctorID          string    // 主刀医生ID
	RoomID            string    // 手术室ID
	ScheduledStart    time.Time // 计划开始时间
	EstimatedDuration int       // 预计时长（分钟）
	IsCancelled       bool      // 是否取消
	CancelledAt       time.Time // 取消时间
	ActualStart       time.Time // 实际开始时间（如果已重新排入）
}

// SterilizationPackage represents a sterilization package
type SterilizationPackage struct {
	ID              string    // 消毒包ID
	Type            string    // 消毒包类型（高温高压/快消）
	SterilizedAt    time.Time // 灭菌完成时间
	AvailableAt     time.Time // 可用时间（灭菌完成+安全库存）
	RoomID          string    // 目标手术室
	Status          string    // 状态：pending/available/in-use/expired
	LastOperationID string    // 最近一次手术ID
}

// Doctor represents a surgeon with availability
type Doctor struct {
	ID          string        // 医生ID
	Name        string        // 医生姓名
	Department  string        // 科室
	Availability []TimeWindow // 可用时段
	Operations  []string      // 已排手术IDs
}

// OperatingRoom represents an operating room
type OperatingRoom struct {
	ID          string    // 手术室ID
	Name        string    // 手术室名称
	Status      string    // 状态：available/occupied/maintenance
	CurrentOpID string    // 当前手术ID
	Maintenance []TimeWindow // 维护时段
}

// Constraint is the interface for all constraints
type Constraint interface {
	CanScheduleAt(ts time.Time, op *Operation, allOps []Operation, packages map[string]*SterilizationPackage) bool
	Validate(ops []Operation, packages map[string]*SterilizationPackage) error
	Description() string
}

// ScheduleRequest represents an emergency evacuation request
type ScheduleRequest struct {
	OperationID     string    // 被取消的手术ID
	PackageID       string    // 需要重新调渡的消毒包ID
	RequestTime     time.Time // 请求时间
	MaxDelayMinutes int       // 最大允许推迟时间
}

// ScheduleResult represents the result of CSP solver
type ScheduleResult struct {
	Success       bool          // 是否找到解
	Operations    []Operation   // 重新排程后的手术列表
	RouteMap      string        // 调渡路线图（ASCII）
	Card          string        // 可打印卡片内容
	ExecutionTime int64         // 执行时间（毫秒）
	Message       string        // 结果消息
}