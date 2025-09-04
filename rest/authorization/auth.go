package authorization

import (
	"context"
	"time"
)

type Authorization interface {
	//GetAccessorPolicy 获取访问者策略配置
	GetAccessorPolicy(ctx context.Context, req *AccessorPolicyArgs) (*AccessorPolicy, error)
	//OperationCheck 单个决策, 返回值，true代表允许，false代表拒绝
	OperationCheck(ctx context.Context, req *OperationCheckArgs) (*OperationCheckResult, error)
	//GetResourceOperations 获取资源操作
	GetResourceOperations(ctx context.Context, req *GetResourceOperationsArgs) ([]*ResourceOperations, error)
	//GetResourceTypeOperations 获取资源类型操作
	GetResourceTypeOperations(ctx context.Context, req *GetResourceTypeOperationsArgs) ([]*ResourceOperations, error)
}

// region  GetAccessorPolicy

type AccessorPolicyArgs struct {
	AccessorID   string `query:"accessor_id"`   //访问者唯一标识, 必填
	AccessorType string `query:"accessor_type"` //访问者类型, user,role,app
	ResourceType string `query:"resource_type"` //资源类型, 该参数不传时，返回所有资源类型的策略配置。
	ResourceID   string `query:"resource_id"`   //资源实例唯一标识, 该参数传入时，resource_type必传, 返回指定资源实例的策略配置。
}

type AccessorPolicy struct {
	ID        string          `json:"id"`         //策略唯一标识
	Resource  *ResourceObject `json:"resource"`   //资源
	Operation *Operations     `json:"operation"`  //操作
	ExpiresAt time.Time       `json:"expires_at"` //到期时间(秒级)，RFC3339格式，UNIX TIME时间纪元(1970-01-01T08:00:00+08:00)表示永久有效
}

type ResourceObject struct {
	ID   string `json:"id"`   //资源唯一标识
	Name string `json:"name"` //资源名称
	Type string `json:"type"` //资源类型
}

type Operations struct {
	Allow []*OperationObject `json:"allow"` //允许操作
	Deny  []*OperationObject `json:"deny"`  //拒绝操作
}

//endregion

//region OperationCheck

type OperationCheckArgs struct {
	Method    string          `json:"method"`    //方法,GET,必填
	Resource  *ResourceObject `json:"resource"`  //资源信息,必填
	Operation []string        `json:"operation"` //检查的操作,必填
}

type OperationCheckResult struct {
	Result bool `json:"result"`
}

//endregion

// region GetResourceOperations

type GetResourceOperationsArgs struct {
	Method    string            `json:"method"`    //方法  GET，必填
	Resources []*ResourceObject `json:"resources"` //资源列表, 必填
}

type ResourceOperations struct {
	ID        string   `json:"id"`        //资源唯一标识
	Operation []string `json:"operation"` //操作
}

//endregion

//region ResourceTypeOperations

type GetResourceTypeOperationsArgs struct {
	Method        string   `json:"method"`         //方法, GET
	ResourceTypes []string `json:"resource_types"` //资源类型数组
}

//endregion
