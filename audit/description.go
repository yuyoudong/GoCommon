package audit

import (
	"fmt"

	audit "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
)

// generateSimplifiedChineseDescription generates Simplified Chinese
func generateSimplifiedChineseDescription(operator *audit.Operator, operation audit.Operation, source, target audit.ResourceObject) string {
	// 操作者的类型、名称
	operatorType, operatorName := generateSimplifiedChineseOperator(operator)

	var operationName string = operation.SimplifiedChineseName()

	// 优先使用更新后的名字，也就是 target 的名字
	var objectName string
	switch {
	case target != nil:
		objectName = target.GetName()
	case source != nil:
		objectName = source.GetName()
	default:
		objectName = "未命名资源"
	}

	return fmt.Sprintf("%s%q%s%q", operatorType, operatorName, operationName, objectName)
}

const (
	simplifiedChineseOperatorTypeUnknown string = "未知类型操作者"
	simplifiedChineseOperatorNameUnknown string = "未知名称"
)

// generateSimplifiedChineseOperator 返回操作者的简体中文类型和名称，用于生成审
// 计日志的描述
func generateSimplifiedChineseOperator(operator *audit.Operator) (operatorType, operatorName string) {
	if operator == nil {
		return simplifiedChineseOperatorTypeUnknown, simplifiedChineseOperatorNameUnknown
	}

	// 类型
	switch operator.Type {
	case audit.OperatorAPP:
		operatorType = "应用"
	case audit.OperatorAuthenticatedUser:
		operatorType = "用户"
	default:
		operatorType = simplifiedChineseOperatorTypeUnknown
	}

	// 名称
	operatorName = operator.Name
	if operatorName == "" {
		operatorName = simplifiedChineseOperatorNameUnknown
	}

	return
}
