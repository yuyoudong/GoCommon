package metadata_manage

import "context"

type Driven interface {
	SendLineage(ctx context.Context, data any) error
	QueryLineage(ctx context.Context, req *QueryLineageReqParams) (*QueryLineageResp, error)
}

type QueryLineageReqParams struct {
	ID        string `query:"id"`
	Type      string `query:"type"`
	Step      string `query:"step"`
	Direction string `query:"direction"`
}
type QueryLineageResp struct {
	Res QueryLineageResult `json:"res"`
}

type QueryLineageResult struct {
	Nodes []*LineageNode `json:"nodes"` // 图数据库中的点
	Edges []*LineageEdge `json:"edges"`
}

type LineageNode struct {
	Id              string `json:"id"`
	Alias           string `json:"alias"`
	Color           string `json:"color"`
	ClassName       string `json:"class_name"`
	Icon            string `json:"icon"`
	DefaultProperty struct {
		Name  string `json:"name"`
		Value string `json:"value"`
		Alias string `json:"alias"`
	} `json:"default_property"`
	Tags       []string `json:"tags"`
	Properties []struct {
		Tag   string         `json:"tag"`
		Props []*LineageProp `json:"props"`
	} `json:"properties"`
}

type LineageProp struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Alias    string `json:"alias"`
	Type     string `json:"type"`
	Disabled bool   `json:"disabled"`
	Checked  bool   `json:"checked"`
}

type LineageEdge struct {
	Id         string        `json:"id"`
	Alias      string        `json:"alias"`
	Color      string        `json:"color"`
	ClassName  string        `json:"class_name"`
	Source     string        `json:"source"`
	Target     string        `json:"target"`
	Properties []interface{} `json:"properties"`
}
