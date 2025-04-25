package task_center

import "context"

type SandboxDriven interface {
	GetSandboxSampleInfo(ctx context.Context, sandboxID string) (*SandboxSpaceDetail, error)
}

type SandboxSpaceDetail struct {
	SandboxID        string  `gorm:"column:sandbox_id;not null" json:"sandbox_id"`             // 沙箱ID
	DepartmentID     string  `gorm:"column:department_id;not null" json:"department_id"`       // 所属部门ID
	DepartmentName   string  `gorm:"column:department_name;not null" json:"department_name"`   // 所属部门名称
	ProjectID        string  `gorm:"column:project_id;not null" json:"project_id"`             // 项目ID
	ProjectName      string  `gorm:"column:project_name;not null" json:"project_name"`         // 项目名称
	ProjectOwnerID   string  `gorm:"column:project_owner_id;not null" json:"project_owner_id"` // 项目负责人ID
	TotalSpace       int32   `gorm:"column:total_space" json:"total_space"`                    // 总的沙箱空间，单位GB
	UsedSpace        float64 `gorm:"-" json:"used_space"`                                      // 已用空间
	RequestSpace     int32   `gorm:"column:request_space"  json:"request_space"`               // 在申请中的容量
	ValidStart       int64   `gorm:"column:valid_start" json:"valid_start"`                    // 有效期开始时间，单位毫秒
	ValidEnd         int64   `gorm:"column:valid_end" json:"valid_end"`                        // 有效期结束时间，单位毫秒
	OperationInt     int32   `gorm:"column:operation;not null" json:"-"`                       // 操作,1创建申请，2扩容申请
	OperationStr     string  `gorm:"-" json:"operation"`                                       // 操作,apply创建申请，extend扩容申
	ExecuteStatusInt int32   `gorm:"column:status;not null" json:"-"`                          // 实施阶段,1待实施，2实施中，3已实施
	ExecuteStatusStr string  `gorm:"-" json:"execute_status"`                                  // 实施阶段,waiting待实施，executing实施中，executed已实施
	AuditStateInt    int32   `gorm:"column:audit_state;not null" json:"-"`                     // 审核状态,1审核中，2审核通过，3未通过
	AuditStateStr    string  `gorm:"-" json:"audit_state"`                                     // 审核状态,1审核中，2审核通过，3未通过
}
