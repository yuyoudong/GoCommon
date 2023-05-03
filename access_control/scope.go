package access_control

//go:generate go get golang.org/x/tools/cmd/stringer
//go:generate $GOPATH/bin/stringer -type=Scope
//go:generate go mod tidy
type Scope int32

const (
	NormalBusinessDomain    Scope = -iota - 1 //业务域
	NormalBusinessStructure                   //业务架构
	NormalBusinessModel                       //主干业务
	NormalBusinessForm                        //业务表
	NormalBusinessFlowchart                   //业务流程图
	NormalBusinessIndicator                   //指标
	NormalBusinessReport                      //业务诊断
	NormalProject                             //项目列表
	NormalPipelineKanban                      //流水线看板
	NormalTaskKanban                          //任务看板
	NormalTask                                //任务列表

	NormalPipeline                 //流水线
	NormalRole                     //角色
	NormalBusinessStandard         //业务标准
	NormalBusinessKnowledgeNetwork //业务知识网络
	NormalDataAcquisition          //数据采集
	NormalDataConnect              //数据连接
	NormalMetadata                 //元数据管理
	NormalDataSecurity             //数据安全
	NormalDataQuality              //数据质量
	NormalDataProcessing           //数据加工
	NormalDataUnderstand           //数据理解

	TaskBusinessModel
	TaskBusinessForm
	TaskBusinessFlowchart
	TaskBusinessIndicator
	SLen int = iota
)

func (i Scope) ToInt32() int32 {
	return int32(i)
}
