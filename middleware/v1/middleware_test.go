package v1

import (
	"testing"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/common"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
)

func TestMain(m *testing.M) {
	// 初始化日志器，避免记录日志时 panic
	log.InitLogger(zapx.LogConfigs{}, &common.TelemetryConf{})

	m.Run()
}
