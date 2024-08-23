package v1

// Action 定义动作
type Action string

const (
	// 读取
	ActionRead Action = "read"
	// 下载
	ActionDownload Action = "download"
)
