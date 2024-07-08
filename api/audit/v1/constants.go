package v1

import (
	"github.com/mileusna/useragent"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util/sets"
)

// BodyTypeResourceOperation 代表数据资源操作
const BodyTypeResourceOperation = "resource_operation"

// OperatorType 当前仅支持 OperatorAuthenticatedUser
const (
	OperatorAuthenticatedUser OperatorType = "authenticated_user"
)

const (
	// 浏览器
	AgentWeb AgentType = "web"
	// 未知类型
	AgentUnknown AgentType = "unknown"
)

// agentWebUserAgentNameSet 定义被视为 AgentWeb 的 UserAgent.Name。UserAgent 由
// github.com/mileusna/useragent 解析 HTTP Header User-Agent 得到。
var agentWebUserAgentNameSet = sets.New(
	useragent.Chrome,
	useragent.Edge,
	useragent.Firefox,
	useragent.HeadlessChrome,
	useragent.InternetExplorer,
	useragent.Opera,
	useragent.OperaMini,
	useragent.OperaTouch,
	useragent.Safari,
	useragent.Vivaldi,
)

// Operation 枚举名称使用 CamelCase，包括动作和资源两部分。例如 ModifyLogicView
//
// Operation 枚举值使用 snake_case，与名称对应。例如 modify_logic_view
//
// TODO: 补充逻辑视图、维度模型、指标相关 Operation
const (
	// 生成接口
	OperationGenerateAPI Operation = "generate_api"
)

// operationNameMap 是 Operation 和名称之间的映射关系
var operationNameMap = map[Operation]string{
	OperationGenerateAPI: "生成接口",
}
