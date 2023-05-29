package access_control

import (
	"reflect"
	"strconv"
)

//go:generate go get golang.org/x/tools/cmd/stringer
//go:generate $GOPATH/bin/stringer -type=Scope
//go:generate go mod tidy
type Scope int32

const (
	BusinessDomainScope           Scope = -1  //业务域
	BusinessStructureScope        Scope = -2  //业务架构
	BusinessModelScope            Scope = -3  //主干业务
	BusinessFormScope             Scope = -4  //业务表
	BusinessFlowchartScope        Scope = -5  //业务流程图
	BusinessIndicatorScope        Scope = -6  //指标
	ProjectScope                  Scope = -8  //项目列表
	PipelineKanbanScope           Scope = -9  //流水线看板
	TaskKanbanScope               Scope = -10 //任务看板
	TaskScope                     Scope = -11 //任务列表
	PipelineScope                 Scope = -12 //流水线
	RoleScope                     Scope = -13 //角色
	BusinessStandardScope         Scope = -14 //业务标准
	BusinessKnowledgeNetworkScope Scope = -15 //业务知识网络
	DataAcquisitionScope          Scope = -16 //数据采集
	DataConnectScope              Scope = -17 //数据连接
	MetadataScope                 Scope = -18 //元数据管理
	DataSecurityScope             Scope = -19 //数据安全
	DataQualityScope              Scope = -20 //数据质量
	DataProcessingScope           Scope = -21 //数据加工
	DataUnderstandScope           Scope = -22 //数据理解
	TaskBusinessModel             Scope = -26 //任务下主干业务
	TaskBusinessForm              Scope = -27 //任务下业务表
	TaskBusinessFlowchart         Scope = -28 //任务下业务流程图
	TaskBusinessIndicator         Scope = -29 //任务下指标
	NewStandardScope              Scope = -30 //新建标准
	TaskNewStandardScope          Scope = -31 //任务下新建标准
)

func (i Scope) ToInt32() int32 {
	return int32(i)
}

type ScopeTransfer struct {
	NormalBusinessDomain    int32 `type:"-1"` //业务域
	NormalBusinessStructure int32 `type:"-2"` //业务架构
	NormalBusinessModel     int32 `type:"-3"` //主干业务
	NormalBusinessForm      int32 `type:"-4"` //业务表
	NormalBusinessFlowchart int32 `type:"-5"` //业务流程图
	NormalBusinessIndicator int32 `type:"-6"` //指标
	//NormalBusinessReport           int32 `type:"-7"`  //业务诊断
	NormalProject                  int32 `type:"-8"`  //项目列表
	NormalPipelineKanban           int32 `type:"-9"`  //流水线看板
	NormalTaskKanban               int32 `type:"-10"` //任务看板
	NormalTask                     int32 `type:"-11"` //任务列表
	NormalPipeline                 int32 `type:"-12"` //流水线
	NormalRole                     int32 `type:"-13"` //角色
	NormalBusinessStandard         int32 `type:"-14"` //业务标准
	NormalBusinessKnowledgeNetwork int32 `type:"-15"` //业务知识网络
	NormalDataAcquisition          int32 `type:"-16"` //数据采集
	NormalDataConnect              int32 `type:"-17"` //数据连接
	NormalMetadata                 int32 `type:"-18"` //元数据管理
	NormalDataSecurity             int32 `type:"-19"` //数据安全
	NormalDataQuality              int32 `type:"-20"` //数据质量
	NormalDataProcessing           int32 `type:"-21"` //数据加工
	NormalDataUnderstand           int32 `type:"-22"` //数据理解
	BusinessModelingTask           int32 `type:"-23"` //业务建模任务
	BusinessStandardizationTask    int32 `type:"-24"` //业务标准化任务
	BusinessIndicatorTask          int32 `type:"-25"` //业务指标梳理任务
	TaskBusinessModel              int32 `type:"-26"` //任务下主干业务
	TaskBusinessForm               int32 `type:"-27"` //任务下业务表
	TaskBusinessFlowchart          int32 `type:"-28"` //任务下业务流程图
	TaskBusinessIndicator          int32 `type:"-29"` //任务下指标
	NormalNewStandard              int32 `type:"-30"` //新建标准
	TaskNewStandard                int32 `type:"-31"` //任务下新建标准
}

func (r *ScopeTransfer) SetValue(tag Scope, value int32) {
	rt := reflect.TypeOf(*r)
	for k := 0; k < rt.NumField(); k++ {
		if rt.Field(k).Tag.Get("type") == strconv.Itoa(int(tag)) {
			reflect.ValueOf(r).Elem().FieldByName(rt.Field(k).Name).SetInt(int64(value))
			return
		}
	}
}

type AccessControl struct {
	Normal Normal     `json:"normal"`
	Task   TaskStruct `json:"task"`
}
type Normal struct {
	NormalBusinessDomain    int32 `json:"business_domain"`         //业务域
	NormalBusinessStructure int32 `json:"enterprise_architecture"` //业务架构
	NormalBusinessModel     int32 `json:"business_model"`          //主干业务
	NormalBusinessForm      int32 `json:"business_form"`           //业务表
	NormalBusinessFlowchart int32 `json:"business_flowchart"`      //业务流程图
	NormalBusinessIndicator int32 `json:"business_indicator"`      //指标
	//NormalBusinessReport           int32 `json:"business_report"`            //业务诊断
	NormalProject                  int32 `json:"project"`                    //项目列表
	NormalPipelineKanban           int32 `json:"pipeline_kanban"`            //流水线看板
	NormalTaskKanban               int32 `json:"task_kanban"`                //任务看板
	NormalTask                     int32 `json:"task"`                       //任务列表
	NormalPipeline                 int32 `json:"pipeline"`                   //流水线
	NormalRole                     int32 `json:"role"`                       //角色
	NormalBusinessStandard         int32 `json:"business_standard"`          //业务标准
	NormalBusinessKnowledgeNetwork int32 `json:"business_knowledge_network"` //业务知识网络
	NormalDataAcquisition          int32 `json:"data_acquisition"`           //数据采集
	NormalDataConnect              int32 `json:"data_connection"`            //数据连接
	NormalMetadata                 int32 `json:"metadata"`                   //元数据管理
	NormalDataSecurity             int32 `json:"data_security"`              //数据安全
	NormalDataQuality              int32 `json:"data_quality"`               //数据质量
	NormalDataProcessing           int32 `json:"data_processing"`            //数据加工
	NormalDataUnderstand           int32 `json:"data_understand"`            //数据理解
	NormalNewStandard              int32 `json:"new_standard"`               //新建标准
}
type TaskStruct struct {
	TaskBusinessModel     int32 `json:"business_model"`     //主干业务
	TaskBusinessForm      int32 `json:"business_form"`      //业务表
	TaskBusinessFlowchart int32 `json:"business_flowchart"` //业务流程图
	TaskBusinessIndicator int32 `json:"business_indicator"` //指标
	TaskNewStandard       int32 `json:"new_standard"`       //新建标准
}
