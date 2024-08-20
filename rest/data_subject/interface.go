package data_subject

import (
	"context"
)

type Driven interface {
	GetDataSubjectByPath(ctx context.Context, paths *GetDataSubjectByPathReq) (res *GetDataSubjectByPathRes, err error)
	GetDataSubjectByID(ctx context.Context, ids []string) (res *DataSubjectListObject, err error)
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

type DataSubjectList struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
	PathID      string `json:"path_id"`
	PathName    string `json:"path_name"`
	Owners      struct {
		UserID   string `json:"user_id"`
		UserName string `json:"user_name"`
	} `json:"owners"`
	CreateBy  string `json:"created_by"`
	CreateAt  int64  `json:"created_at"`
	UpdatedBy string `json:"updated_by"`
	UpdatedAt int64  `json:"updated_at"`
}
type DataSubjectListObject struct {
	Objects []DataSubjectList `json:"object"`
}

func (d *DataSubjectListObject) ToDataSubjectMap() (dataSubjectMap map[string]DataSubjectList) {
	dataSubjectMap = make(map[string]DataSubjectList)
	for _, v := range d.Objects {
		dataSubjectMap[v.ID] = v
	}
	return
}
