package access_control

//go:generate go get golang.org/x/tools/cmd/stringer
//go:generate $GOPATH/bin/stringer -type=Scope
//go:generate go mod tidy
type Scope int32

const (
	BusinessDomainScope              Scope = -iota - 1 //业务域
	BusinessStructureScope                             //业务架构
	BusinessModelScope                                 //主干业务
	BusinessFormScope                                  //业务表
	BusinessFlowchartScope                             //业务流程图
	BusinessIndicatorScope                             //指标
	BusinessReportScope                                //业务诊断
	ProjectScope                                       //项目列表
	PipelineKanbanScope                                //流水线看板
	TaskKanbanScope                                    //任务看板
	TaskScope                                          //任务列表
	PipelineScope                                      //流水线
	RoleScope                                          //角色
	BusinessStandardScope                              //业务标准
	BusinessKnowledgeNetworkScope                      //业务知识网络
	DataAcquisitionScope                               //数据采集
	DataConnectScope                                   //数据连接
	MetadataScope                                      //元数据管理
	DataSecurityScope                                  //数据安全
	DataQualityScope                                   //数据质量
	DataProcessingScope                                //数据加工
	DataUnderstandScope                                //数据理解
	BusinessModelingTaskScope                          //业务建模任务
	BusinessStandardizationTaskScope                   //业务标准化任务
	BusinessIndicatorTaskScope                         //业务指标梳理任务
	//TaskBusinessModel
	//TaskBusinessForm
	//TaskBusinessFlowchart
	//TaskBusinessIndicator

	SLen int = iota
)

func (i Scope) ToInt32() int32 {
	return int32(i)
}
