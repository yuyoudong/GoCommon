package data_subject

import (
	"context"
)

type Driven interface {
	GetDataSubjectByPath(ctx context.Context, paths *GetDataSubjectByPathReq) (res *GetDataSubjectByPathRes, err error)
}

//region GetDataSubjectByPath

type GetDataSubjectByPathReq struct {
	Paths []string `json:"paths" binding:"required,gt=0,unique"`
}

type GetDataSubjectByPathRes struct {
	DataSubjects map[string]*DataSubjectInternal `json:"departments"`
}

type DataSubjectInternal struct {
	DomainID    uint64 `json:"domain_id"`   // 雪花id
	ID          string `json:"id"`          // 对象id，uuid
	Name        string `json:"name"`        // 名称
	Description string `json:"description"` // 描述
	Type        int8   `json:"type"`        // 类型：1：业务域，2：主题域，3：业务对象，4：业务活动，5：逻辑实体，6：属性
	PathID      string `json:"path_id"`     // 路径ID
	Path        string `json:"path"`        // 路径
	Owners      string `json:"owners"`      // 拥有者
}

//endregion
