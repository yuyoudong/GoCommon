package af_sailor

import (
	"context"
)

type Driven interface {
	QueryRecLabelList(ctx context.Context, req *QueryRecommendLabelReq) (*SailorResp, error) // 获取标签推荐列表
}

type QueryRecommendLabelReq struct {
	RecommendLabelReq []*RecommendLabelReq `json:"query_items"  binding:"gte=0,lte=20,required,dive"` //批量推荐,最少一个数组，最大20个数组
}

type RecommendLabelReq struct {
	Name         string `json:"name" form:"name" binding:"required,VerifyXssString,max=128" example:"A表"`                           // 名称
	Description  string `json:"description" form:"description" binding:"VerifyXssString,max=300" example:"用于信息系统建设的业务表"` // 描述
	CategoryId   string `json:"category_id" form:"category_id" binding:"omitempty,ValidateSnowflakeID,max=20" example:"1"`           //标签分类ID
	RangeTypeKey string `json:"range_type_key" form:"range_type_key" binding:"omitempty,max=64" example:"3"`                         // 应用范围类型值（字典项码值）
}

type QueryBatchRecommendLabelResp struct {
	RecommendLabelResp []*SailorDataResp `json:"items"` //批量标签列表
}

//type RecommendLabelResp struct {
//	ID           string `json:"id" form:"id" binding:"required,min=1,max=20" example:"1"`                          //标签ID
//	Name         string `json:"name" form:"name" binding:"required,min=1,max=50" example:"信息建设"`                   // 标签名称
//	CategoryName string `json:"category_name" form:"category_name" binding:"required,min=1,max=50" example:"信息系统"` // 标签分类名称
//	//Description string           `json:"description" form:"description" binding:"max=300" example:"用于信息系统建设的业务表的标签"` // 标签描述
//	RangeTypeKey string `json:"range_type"  example:"1"` // 应用范围类型值（字典项码值）
//}

type SailorResp struct {
	Code int               `json:"code"`
	Msg  string            `json:"msg"`
	Data []*SailorDataResp `json:"data"`
}

type SailorDataResp struct {
	Name         string                `json:"name" form:"name" binding:"required,min=1,max=50" example:"信息建设"` // 标签名称
	RangeTypeKey string                `json:"range_type" form:"range_type"  example:"1"`                           // 应用范围类型值（字典项码值）
	Rec          []*SailorDataListResp `json:"rec"`                                                                 //推荐结果列表
}

type SailorDataListResp struct {
	ID           string `json:"id" form:"id" binding:"required,min=1,max=20" example:"1"`                              //标签ID
	Name         string `json:"name" form:"name" binding:"required,min=1,max=50" example:"信息建设"`                   // 标签名称
	CategoryName string `json:"category_name" form:"category_name" binding:"required,min=1,max=50" example:"信息系统"` // 标签分类名称
	RangeTypeKey string `json:"range_type" form:"range_type" example:"1"`                                              // 应用范围类型值（字典项码值）
	//Description string   `json:"description" form:"description" binding:"max=300" example:"用于信息系统建设的业务表的标签"` // 标签描述
}
