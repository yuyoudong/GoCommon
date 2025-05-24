package configuration_center

//region GetDictItemType

type GetDictItemTypeReq struct {
	DictType  []string `query:"dict_type"`
	QueryType string   `query:"query_type"`
}

type CheckDictTypeKeyReq struct {
	DictTypeKey []*DictTypeKey `json:"dict_type_key" binding:"required,dive"`
}

type DictTypeKey struct {
	DictType string `json:"dict_type" form:"dict_type" binding:"required"`
	DictKey  string `json:"dict_key" form:"dict_key" binding:"required"`
	Field    string `json:"field" form:"field" binding:"required"`
}

type GetDictItemTypeResp struct {
	DictSlice []*DictItemType `json:"dicts"`
}

type DictItemType struct {
	DictType     string              `json:"dict_type"`
	DictItemResp []*DictItemRespUnit `json:"dict_item_resp"`
}

type DictItemRespUnit struct {
	Id          string `json:"id"`
	DictKey     string `json:"dict_key"`
	DictValue   string `json:"dict_value"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
}

//region GetDictItemPage

type GetDictItemPageReq struct {
	Offset    int    `json:"offset" form:"offset,default=1" binding:"omitempty,min=1" default:"1"`                      // 页码，默认1
	Limit     int    `json:"limit" form:"limit,default=20" binding:"omitempty,min=1,max=2000" default:"10"`             // 每页大小，默认10
	Direction string `json:"direction" form:"direction,default=desc" binding:"omitempty,oneof=asc desc" default:"desc"` // 排序方向，枚举：asc：正序；desc：倒序。默认倒序
	Sort      string `json:"sort" form:"sort,default=id" binding:"omitempty,oneof=updated_at name id" default:"id"`     // 排序类型，枚举：created_at：按创建时间排序；updated_at：按更新时间排序。默认按创建时间排序
	Name      string `json:"name" form:"name" binding:"VerifyXssString,omitempty,max=128"`                              // 关键字查询，字符无限制
	DictId    string `json:"dict_id" form:"dict_id" binding:"required,ValidateSnowflakeID"`                             //字典ID
}

type GetDictItemPageRes struct {
	DictItemResp []*DictItemRespUnit `json:"entries" binding:"required"`
	TotalCount   int64               `json:"total_count" binding:"required,ge=0" example:"3"`
}

//endregion
