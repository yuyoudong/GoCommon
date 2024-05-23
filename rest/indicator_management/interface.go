package indicator_management

import (
	"context"
)

type Driven interface {
	QueryDomainIndicators(ctx context.Context, flag string, id ...string) (*QueryDomainIndicatorsResp, error)
	QueryDomainIndicatorCountMap(ctx context.Context, flag string, id ...string) (map[string]int64, error)
}

// region QueryDomainIndicators

const (
	QueryFlagAll   = "all"
	QueryFlagCount = "count"
	QueryFlagTotal = "total"
)

type QueryDomainIndicatorsArgs struct {
	Flag string   `json:"flag"` //如果是all, 返回所有的数量；如果是count, 返回下面数组的数量,  如果是total ，只返回总的数量即可
	ID   []string `json:"id"`   //业务域，业务对象ID
}

type QueryDomainIndicatorsResp struct {
	Total       int64                     `json:"total"`
	RelationNum []DomainIndicatorRelation `json:"relation_num"`
}

type DomainIndicatorRelation struct {
	SubjectDomainID string `json:"subject_domain_id"` //业务域，业务对象ID
	RelationCount   int64  `json:"relation_count"`    //关联的服务数量
}

// endregion
