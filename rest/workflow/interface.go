package workflow

import (
	"context"
	"time"
)

type WorkflowDriven interface {
	GetAuditProcessDefinition(ctx context.Context, procDefKey string) (res *ProcessDefinitionGetRes, err error)
}

type ProcessDefinitionGetRes struct {
	Id             string      `json:"id"`
	Key            string      `json:"key"`
	Name           string      `json:"name"`
	Type           string      `json:"type"`
	TypeName       string      `json:"type_name"`
	CreateTime     time.Time   `json:"create_time"`
	CreateUserName string      `json:"create_user_name"`
	TenantId       string      `json:"tenant_id"`
	Description    interface{} `json:"description"`
	Effectivity    int         `json:"effectivity"` // 0 有效  1 无效
}
