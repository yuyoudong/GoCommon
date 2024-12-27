package label

import (
	"context"
)

type Driven interface {
	QueryRecLabelList(ctx context.Context, req *QueryRecommendLabelReq) (*QueryRecommendLabelResp, error) // 获取标签推荐列表
	GetLabelByIds(ctx context.Context, ids []string) (*LabelListResp, error)
}

type QueryRecommendLabelReq struct {
	RecommendLabelReq []*RecommendLabelReq `json:"query_items"  binding:"gte=0,lte=20,required,dive"` //批量推荐,最少一个数组，最大20个数组
}

type RecommendLabelReq struct {
	Name         string `json:"name" form:"name" binding:"required,VerifyXssString,max=128" example:"A表"`                           // 名称
	Description  string `json:"description" form:"description" binding:"VerifyXssString,max=300" example:"用于信息系统建设的业务表"` // 描述
	CategoryId   string `json:"category_id" form:"category_id" binding:"omitempty,ValidateSnowflakeID,max=20" example:"1"`           //标签分类ID
	RangeTypeKey string `json:"range_type_key" form:"range_type_key" binding:"omitempty,max=64" example:"3"`                         // 区域类型值（字典项码值）
}

type QueryRecommendLabelResp struct {
	RecommendLabelResp []*RecommendLabelResp `json:"items"`
}

type RecommendLabelResp struct {
	ID           string `json:"id" form:"id" binding:"required,min=1,max=20" example:"1"`                              //标签ID
	Name         string `json:"name" form:"name" binding:"required,min=1,max=50" example:"信息建设"`                   // 标签名称
	CategoryName string `json:"category_name" form:"category_name" binding:"required,min=1,max=50" example:"信息系统"` // 标签分类名称
	//Description string           `json:"description" form:"description" binding:"max=300" example:"用于信息系统建设的业务表的标签"` // 标签描述
}
type IdsReq struct {
	Ids []string `json:"id" form:"id"  binding:"gte=1,lte=20,required,dive,ValidateSnowflakeID"` // ids集合，最小数组长度1，最大数组长度20
}
type LabelListResp struct {
	LabelResp []*LabelResp `json:"label_resp" binding:"required"` //标签列表
}
type LabelResp struct {
	ID   string `json:"id" form:"id" binding:"required,max=20" example:"1"`            // 唯一id
	Name string `json:"name" form:"name" binding:"required,max=30" example:"1"`        // 标签名称
	Path string `json:"path" form:"path" binding:"omitempty,max=2000" example:"a/b/c"` // 标签路径
}
