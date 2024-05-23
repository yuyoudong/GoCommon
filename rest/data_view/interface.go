package data_view

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
)

type Driven interface {
	DeleteRelated(ctx context.Context, req *DeleteRelatedReq) error
	QueryViewCount(ctx context.Context, flag string, id ...string) (*QueryViewDetailBySubjectIDResp, error)
	QueryViewCountInMap(ctx context.Context, flag string, id ...string) (map[string]int64, error)
}

// region DeleteRelated

type DeleteRelatedReq struct {
	SubjectDomainIDs []string      `json:"subject_domain_ids"`
	LogicEntityIDs   []string      `json:"logic_entity_ids"`
	MoveDeletes      []*MoveDelete `json:"move_deletes"`
}

type MoveDelete struct {
	SubjectDomainID string `json:"subject_domain_id"`
	LogicEntityID   string `json:"logic_entity_id"`
}

func (d *DeleteRelatedReq) Empty() bool {
	return len(d.LogicEntityIDs) <= 0 && len(d.SubjectDomainIDs) <= 0 && len(d.MoveDeletes) <= 0
}

func (d *DeleteRelatedReq) Reader() io.Reader {
	bts, _ := json.Marshal(d)
	return bytes.NewReader(bts)
}

// DeleteRelated end

//region QueryViewDetailBySubjectIDReq

const (
	QueryFlagAll   = "all"
	QueryFlagCount = "count"
	QueryFlagTotal = "total"
)

type QueryViewDetailBySubjectIDReq struct {
	Flag string   `json:"flag"` //如果是all, 返回所有的数量；如果是count, 返回下面数组的数量,  如果是total ，只返回总的数量即可
	ID   []string `json:"id"`   //业务域，业务对象ID
}

type QueryViewDetailBySubjectIDResp struct {
	Total       int64                `json:"total"`
	RelationNum []DomainViewRelation `json:"relation_num"`
}

type DomainViewRelation struct {
	SubjectDomainID string `json:"subject_domain_id"` //业务域，业务对象ID
	RelationViewNum int64  `json:"relation_view_num"`
}

//QueryViewDetailBySubjectIDReq end
