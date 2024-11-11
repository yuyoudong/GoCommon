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
