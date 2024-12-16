package metadata_manage

import (
	"context"
	"encoding/json"
	"github.com/samber/lo"
	"time"
)

type Driven interface {
	SendLineage(ctx context.Context, data any) error
	QueryLineage(ctx context.Context, req *QueryLineageReqParams) (*QueryLineageResp, error)
	QueryLineageTable(ctx context.Context, id ...string) (*QueryLineageTableResp, error)
}

// QueryLineageNodes region

type QueryLineageReqParams struct {
	ID        string `query:"id"`
	Type      string `query:"type"`
	Step      string `query:"step"`
	Direction string `query:"direction"`
}

type QueryLineageResp struct {
	Nodes []LineageNode `json:"nodes"`
	Edges []LineageEdge `json:"edges"`
}

type LineageEdge struct {
	Id     string   `json:"id"`
	Type   string   `json:"type"`
	Parent []string `json:"parent"`
	Child  []string `json:"child"`
}

type LineageNode struct {
	Id       string `json:"id"`
	NodeType string `json:"node_type"`
	Detail   any    `json:"detail"`
}

func (n *LineageNode) Column() *Column {
	results := new(Column)
	json.Unmarshal(lo.T2(json.Marshal(n.Detail)).A, results)
	return results
}
func (n *LineageNode) Table() *Table {
	results := new(Table)
	json.Unmarshal(lo.T2(json.Marshal(n.Detail)).A, results)
	return results
}
func (n *LineageNode) Indicator() *Indicator {
	results := new(Indicator)
	json.Unmarshal(lo.T2(json.Marshal(n.Detail)).A, results)
	return results
}

// Column 数据血缘的字段
type Column struct {
	UniqueId       string    `json:"unique_id"`       //列的唯一id
	Uuid           string    `json:"uuid"`            //字段的uuid
	TechnicalName  string    `json:"technical_name"`  //列技术名称
	BusinessName   string    `json:"business_name"`   //列业务名称
	Comment        string    `json:"comment"`         //字段注释
	DataType       string    `json:"data_type"`       //字段的数据类型
	PrimaryKey     bool      `json:"primary_key"`     //是否主键
	TableUuid      string    `json:"table_uuid"`      //属于血缘表的uuid
	ExpressionName string    `json:"expression_name"` //column的生成表达式
	ColumnUids     string    `json:"column_uids"`     //column的生成依赖的column的uid
	ActionType     string    `json:"action_type"`     //操作类型:insert,update,delete
	CreatedAt      time.Time `json:"created_at"`      //创建时间
	UpdatedAt      time.Time `json:"updated_at"`      //更新时间
}

// Table 业务表信息
type Table struct {
	UniqueId       string    `json:"unique_id"`        //表的uuid
	Uuid           string    `json:"uuid"`             //唯一id
	TechnicalName  string    `json:"technical_name"`   //表技术名称
	BusinessName   string    `json:"business_name"`    //表业务名称
	Comment        string    `json:"comment"`          //表注释
	TableType      string    `json:"table_type"`       //表类型
	DatasourceId   string    `json:"datasource_id"`    //数据源id
	DatasourceName string    `json:"datasource_name"`  //数据源名称
	OwnerId        string    `json:"owner_id"`         //数据Ownerid
	OwnerName      string    `json:"owner_name"`       //数据OwnerName
	DepartmentId   string    `json:"department_id"`    //所属部门id
	DepartmentName string    `json:"department_name"`  //所属部门mame
	InfoSystemId   string    `json:"info_system_id"`   //信息系统id
	InfoSystemName string    `json:"info_system_name"` //信息系统名称
	DatabaseName   string    `json:"database_name"`    //数据库名称
	CatalogName    string    `json:"catalog_name"`     //数据源catalog名称
	CatalogAddr    string    `json:"catalog_addr"`     //数据源地址
	CatalogType    string    `json:"catalog_type"`     //数据库类型名称
	ActionType     string    `json:"action_type"`      //操作类型:insert,update,delete
	CreatedAt      time.Time `json:"created_at"`       //创建时间
	UpdatedAt      time.Time `json:"updated_at"`       //更新时间
}

type Indicator struct {
	Uuid             string    `json:"uuid"`              //指标的uuid
	Name             string    `json:"name"`              //指标名称
	Description      string    `json:"description"`       //指标名称描述
	Code             string    `json:"code"`              //指标编号
	IndicatorType    string    `json:"indicator_type"`    //指标类型:atomic原子derived衍生composite复合
	Expression       string    `json:"expression"`        //指标表达式，如果指标是原子或复合指标时
	IndicatorUuids   string    `json:"indicator_uuids"`   //引用的指标uuid
	TimeRestrict     string    `json:"time_restrict"`     //时间限定表达式，如果指标是衍生指标时
	ModifierRestrict string    `json:"modifier_restrict"` //普通限定表达式，如果指标是衍生指标时
	OwnerUid         string    `json:"owner_uid"`         //数据ownerID
	OwnerName        string    `json:"owner_name"`        //数据owner名称
	DepartmentId     string    `json:"department_id"`     //所属部门id
	DepartmentName   string    `json:"department_name"`   //所属部门名称
	ColumnUuids      string    `json:"column_uuids"`      //依赖的字段的uuid
	ActionType       string    `json:"action_type"`       //操作类型:insert,update,delete
	CreatedAt        time.Time `json:"created_at"`        //创建时间
	UpdatedAt        time.Time `json:"updated_at"`        //更新时间
}

//endregion

// QueryLineageTableReq region

type QueryLineageTableReq struct {
	ID string `query:"id"` //表的UUID，逗号分割的字符串
}

type QueryLineageTableResp struct {
	Entries []*Table `json:"entries"`
}

//endregion
