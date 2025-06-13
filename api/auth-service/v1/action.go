package v1

// Action 定义动作
type Action string

const (
	ActionRead     Action = "read"     // 读取
	ActionDownload Action = "download" // 下载
	ActionManage   Action = "manage"   // 管理
)
