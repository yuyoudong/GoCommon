package access_control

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
	//BusinessModelingTaskScope        Scope = -23 //业务建模任务
	//BusinessStandardizationTaskScope Scope = -24 //业务标准化任务
	//BusinessIndicatorTaskScope       Scope = -25 //业务指标梳理任务
	TaskBusinessModel     Scope = -26 //任务下主干业务
	TaskBusinessForm      Scope = -27 //任务下业务表
	TaskBusinessFlowchart Scope = -28 //任务下业务流程图
	TaskBusinessIndicator Scope = -29 //任务下指标
	NewStandardScope      Scope = -30 //新建标准
	//BusinessNewStandardizationTaskScope Scope = -30 //新建标准任务
	//BusinessAcquisitionTaskScope        Scope = -31 //数据采集任务
	//BusinessProcessingTaskScope         Scope = -32 //数据加工任务

	SLen int = 29
)

func (i Scope) ToInt32() int32 {
	return int32(i)
}
