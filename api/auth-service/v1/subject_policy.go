package v1

// SubjectPolicy 描述了哪个操作者，执行哪些动作
type SubjectPolicy struct {
	// 操作者类型
	SubjectType SubjectType `json:"subject_type,omitempty"`
	// 操作者 ID
	SubjectID string `json:"subject_id,omitempty"`
	// 动作列表
	Actions []Action `json:"actions,omitempty"`
}
