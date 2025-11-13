package authorization

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"time"
)

type Authorization interface {
	//CreatePolicy  新建策略
	CreatePolicy(ctx context.Context, req []*CreatePolicyReq) (*CreatePolicyResp, error)
	//UpdatePolicy  更新策略
	UpdatePolicy(ctx context.Context, ids string, req []*UpdatePolicyReq) error
	//DeletePolicy  删除策略
	DeletePolicy(ctx context.Context, ids string) error
	//GetAccessorPolicy 获取访问者策略配置
	GetAccessorPolicy(ctx context.Context, req *AccessorPolicyArgs) (*base.PageResult[AccessorPolicy], error)
	//OperationCheck 单个决策, 返回值，true代表允许，false代表拒绝
	OperationCheck(ctx context.Context, req *OperationCheckArgs) (*OperationCheckResult, error)
	//GetResourcePolicy 获取资源实例策略配置
	GetResourcePolicy(ctx context.Context, req *GetResourcePolicyReq) (*base.PageResult[ResourcePolicy], error)
}

// region  GetAccessorPolicy

type AccessorPolicyArgs struct {
	AccessorID   string `query:"accessor_id"`   //访问者唯一标识, 必填
	AccessorType string `query:"accessor_type"` //访问者类型, user,role,app
	ResourceType string `query:"resource_type"` //资源类型, 该参数不传时，返回所有资源类型的策略配置。
	ResourceID   string `query:"resource_id"`   //资源实例唯一标识, 该参数传入时，resource_type必传, 返回指定资源实例的策略配置。
	Offset       int64  `query:"offset"`        //获取数据起始下标
	Limit        int64  `query:"limit"`         //获取数据量
	//返回的额外信息：
	//obligation_types：义务类型
	//obligations：义务
	Include []string `query:"include"`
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
	Method    string         `json:"method"`    //方法,GET,必填
	Accessor  Accessor       `json:"accessor"`  //访问者,必填
	Resource  ResourceObject `json:"resource"`  //资源信息,必填
	Operation []string       `json:"operation"` //检查的操作,必填
	Include   []string       `json:"include"`   //是否包含义务，operation_obligations
}

type OperationCheckResult struct {
	Result  bool                   `json:"result"`
	Include *ObligationIncludeBody `json:"include,omitempty"`
}

type ObligationIncludeBody struct {
	OperationObligations []OperationObligation `json:"operation_obligations"`
}

type OperationObligation struct {
	Operation   string       `json:"operation"`
	Obligations []Obligation `json:"obligations"`
}

type Obligation struct {
	Value  ObligationValue `json:"value"`
	TypeId string          `json:"type_id"`
}

type ObligationValue struct {
	Scope string `json:"scope"`
}

func (o *OperationCheckResult) OperationScope() string {
	if o.Include == nil || len(o.Include.OperationObligations) <= 0 {
		return ""
	}
	if len(o.Include.OperationObligations[0].Obligations) <= 0 {
		return ""
	}
	return o.Include.OperationObligations[0].Obligations[0].Value.Scope
}

//endregion

//region CreatePolicy

type CreatePolicyReq struct {
	Accessor  Accessor       `json:"accessor"`
	Resource  ResourceObject `json:"resource"`
	Operation Operations     `json:"operation"`
	ExpiresAt string         `json:"expires_at"`
}

type Accessor struct {
	ID   string `json:"id"`   //资源唯一标识
	Type string `json:"type"` //资源类型
	Name string `json:"name"` //资源名称
}

type CreatePolicyResp struct {
	Ids []string `json:"ids"`
}

//endregion

//region UpdatePolicy

type UpdatePolicyReq struct {
	Operation Operations `json:"operation"`
	ExpiresAt string     `json:"expires_at"`
}

//endregion

//region DeletePolicy

type PathIDReq struct {
	Ids string `json:"ids" uri:"ids"`
}

//endregion

//region GetResourcePolicy

type GetResourcePolicyReq struct {
	ResourceID   string `query:"resource_id"`   //资源唯一标识
	ResourceType string `query:"resource_type"` //资源类型
	Offset       int64  `query:"offset"`        //获取数据起始下标
	Limit        int64  `query:"limit"`         //获取数据量
	//返回的额外信息：
	//obligation_types：义务类型
	//obligations：义务
	Include []string `query:"include"`
}

type ResourcePolicy struct {
	ID        string     `json:"id"`         //策略ID
	Accessor  Accessor   `json:"accessor"`   //访问者
	Operation Operations `json:"operation"`  //操作
	ExpiresAt time.Time  `json:"expires_at"` //到期时间(秒级)
}

//endregion
