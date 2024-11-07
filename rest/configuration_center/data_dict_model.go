package configuration_center

import (
	"github.com/samber/lo"
)

//region GetDictItemType

type GetDictItemTypeReq struct {
	DictType  []string `query:"dict_type"`
	QueryType string   `query:"query_type"`
}

type GetDictItemTypeResp struct {
	checkDict map[string]*DictItemType `json:"-"`
	DictSlice []*DictItemType          `json:"dicts"`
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

func (g *GetDictItemTypeResp) init() {
	if len(g.DictSlice) > 0 && len(g.checkDict) <= 0 {
		g.checkDict = make(map[string]*DictItemType)
		g.checkDict = lo.SliceToMap(g.DictSlice, func(item *DictItemType) (string, *DictItemType) {
			return item.DictType, item
		})
	}
}

// Filter 过滤下还有哪些
func (g *GetDictItemTypeResp) Filter(dictType string, values ...string) []string {
	results := make([]string, 0)
	if len(g.DictSlice) <= 0 {
		return results
	}
	//初始化下
	g.init()
	dictValue, ok := g.checkDict[dictType]
	if !ok {
		return results
	}
	dictValueMap := lo.SliceToMap(dictValue.DictItemResp, func(item *DictItemRespUnit) (string, *DictItemRespUnit) {
		return item.DictKey, item
	})
	for _, v := range values {
		if _, ok := dictValueMap[v]; !ok {
			continue
		}
		results = append(results, v)
	}
	return results
}

// Check 给定的值必须满足条件才行
func (g *GetDictItemTypeResp) Check(dictType string, values ...string) bool {
	if len(values) == 0 {
		return true
	}
	if len(g.DictSlice) <= 0 && len(values) > 0 {
		return false
	}
	g.init()

	dictValue, ok := g.checkDict[dictType]
	if !ok {
		return false
	}
	dictValueMap := lo.SliceToMap(dictValue.DictItemResp, func(item *DictItemRespUnit) (string, *DictItemRespUnit) {
		return item.DictKey, item
	})
	for _, v := range values {
		if _, ok := dictValueMap[v]; !ok {
			return false
		}
	}
	return true
}

//endregion
