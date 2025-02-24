package task_center

import (
	"context"
)

type Driven interface {
	GetTaskDetailById(ctx context.Context, id string) (*GetTaskDetailByIdRes, error)
	GetStandardFormAggregationInfo(ctx context.Context, formID string) (*StandardFormAggregationInfo, error)
}

// region GetTaskDetailById

type GetTaskDetailByIdRes struct {
	Id                          string   `json:"id"`                             // 任务id
	Name                        string   `json:"name"`                           // 任务名称
	ProjectId                   string   `json:"project_id"`                     // 项目id
	ProjectName                 string   `json:"project_name"`                   // 项目名称
	Image                       string   `json:"image"`                          // 项目图片
	StageId                     string   `json:"stage_id"`                       // 阶段id
	StageName                   string   `json:"stage_name"`                     // 阶段名称
	NodeId                      string   `json:"node_id"`                        // 节点id
	NodeName                    string   `json:"node_name"`                      // 节点名称
	Status                      string   `json:"status"`                         // 任务状态
	ConfigStatus                string   `json:"config_status"`                  // 任务配置状态，标记缺失的依赖，业务域或者主干业务
	ExecutableStatus            string   `json:"executable_status"`              // 任务的可执行状态
	Deadline                    int64    `json:"deadline"`                       // 截止日期
	Overdue                     string   `json:"overdue"`                        // 是否逾期
	Priority                    string   `json:"priority"`                       // 任务优先级
	ExecutorId                  string   `json:"executor_id"`                    // 任务执行人id
	ExecutorName                string   `json:"executor_name"`                  // 任务执行人
	Description                 string   `json:"description"`                    // 任务描述
	CreatedBy                   string   `json:"created_by"`                     // 创建人
	CreatedAt                   int64    `json:"created_at"`                     // 创建时间
	UpdatedBy                   string   `json:"updated_by"`                     // 修改人
	UpdatedAt                   int64    `json:"updated_at"`                     // 修改时间
	OrgType                     *int     `json:"org_type,omitempty"`             //标准分类
	TaskType                    string   `json:"task_type"`                      // 任务类型
	DomainId                    string   `json:"domain_id,omitempty"`            //业务流程id
	DomainName                  string   `json:"domain_name,omitempty"`          //业务流程名字
	BusinessModelID             string   `json:"business_model_id,omitempty"`    //主干业务id
	BusinessModelName           string   `json:"business_model_name,omitempty"`  //主干业务id
	ParentTaskId                string   `json:"parent_task_id,omitempty"`       //父任务的Id
	NewMainBusinessId           string   `json:"new_main_business_id"`           //新建主干业务任务的主干业务ID,只有新建主干业务有
	DataCatalogID               []string `json:"data_catalog_id"`                //关联数据资源目录
	DataComprehensionTemplateID string   `json:"data_comprehension_template_id"` //关联数据理解模板
}

//endregion

//region StandardFormAggregationInfo

type StandardFormAggregationInfo struct {
	StandardFormId        string   `json:"standard_form_id"`    //ID
	StandardFormName      string   `json:"standard_form_name"`  //技术名
	ViewsBusinessName     []string `json:"views_business_name"` //归集的逻辑逻辑视图的业务名称
	DatasourceID          string   `json:"datasource_id"`       //数据源ID
	DatasourceCatalogName string   `json:"data_catalog_name"`   //数据源的catalogName
	DatasourceSchema      string   `json:"datasource_schema"`   //数据源的库的schema
}

//endRegion
