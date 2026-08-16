package model

// 风险等级常量
const (
	RiskLevelLow    = "低"
	RiskLevelMedium = "中"
	RiskLevelHigh   = "高"
)

// 病害状态常量
const (
	DiseaseStatusOpen       = "open"
	DiseaseStatusProcessing = "processing"
	DiseaseStatusClosed     = "closed"
)

// 维修单状态常量
const (
	RepairOrderStatusOngoing   = "ongoing"
	RepairOrderStatusCompleted = "completed"
)

// 复验结果常量
const (
	ReviewResultPass = "pass"
	ReviewResultFail = "fail"
)

// Joint 伸缩缝
type Joint struct {
	ID       string `json:"id"`
	BridgeID string `json:"bridge_id"`
	Location string `json:"location"`
}

// InspectionRecord 巡检记录
type InspectionRecord struct {
	ID        string `json:"id"`
	JointID   string `json:"joint_id"`
	Inspector string `json:"inspector"`
	Time      string `json:"time"`
	Note      string `json:"note"`
}

// Disease 病害
type Disease struct {
	ID          string `json:"id"`
	JointID     string `json:"joint_id"`
	BridgeID    string `json:"bridge_id"`
	Level       string `json:"level"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

// RepairOrder 维修单
type RepairOrder struct {
	ID        string `json:"id"`
	DiseaseID string `json:"disease_id"`
	Assignee  string `json:"assignee"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// Review 复验记录
type Review struct {
	ID         string `json:"id"`
	DiseaseID  string `json:"disease_id"`
	Result     string `json:"result"`
	ReviewedAt string `json:"reviewed_at"`
	Note       string `json:"note"`
}
