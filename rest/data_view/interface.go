package data_view

import "context"

type Driven interface {
	DeleteRelated(ctx context.Context, subjectDomainId string) error
	QueryViewCount(ctx context.Context, req *QueryViewCountReq) (*QueryViewCountResp, error)
	QueryViewDetailInMap(ctx context.Context, subjectID []string) (map[string]*FormViewInfo, error)
}

// region QueryViewCount

type QueryViewCountReq struct {
	ViewType int32 `json:"view_type"`
}

type QueryViewCountResp struct {
	LogicalEntityViewCount int `json:"level_logical_view"`
}

// QueryViewCount end

//region QueryViewDetailBySubjectIDReq

type QueryViewDetailBySubjectIDReq struct {
	SubjectID []string `json:"subject_id"`
}

type QueryViewDetailBySubjectIDResp struct {
	FormViewInfos []*FormViewInfo `json:"form_view_infos"`
}

type FormViewInfo struct {
	ID            string `json:"id"`             // 逻辑视图uuid
	TechnicalName string `json:"technical_name"` // 表技术名称
	BusinessName  string `json:"business_name"`  // 表业务名称
	Type          string `json:"type"`           // 逻辑视图来源 1：数据源、2：用户、3：应用
	DatasourceID  string `json:"datasource_id"`  // 数据源id
	OwnerId       string `json:"owner_id"`       // 数据Ownerid
	SubjectId     string `json:"subject_id"`     // 主题域id
	DepartmentId  string `json:"department_id"`  // 所属部门id
	Description   string `json:"description"`    // 逻辑视图描述
}

//endregion
