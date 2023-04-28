package access_control

//go:generate go get golang.org/x/tools/cmd/stringer
//go:generate $GOPATH/bin/stringer -type=Resource
//go:generate go mod tidy
type Resource int32

const (
	BusinessDomain               Resource = iota + 1 //业务域
	BusinessModel                                    //主干业务
	BusinessForm                                     //业务表
	BusinessFlowchart                                //流程图
	BusinessIndicator                                //指标
	UnpublishedBusinessModel                         //任务下主干业务
	UnpublishedBusinessForm                          //任务下业务表
	UnpublishedBusinessFlowchart                     //任务下流程图
	UnpublishedBusinessIndicator                     //任务下指标
	Project                                          //项目
	Task                                             //任务
	OperationLog                                     //操作日志
	Flowchart                                        //流水线
	Role                                             //角色
	BusinessStructure                                //业务架构

	BusinessStandard             //业务标准
	BusinessKnowledgeNetwork     //业务知识网络
	DataAcquisition              //数据采集
	DataConnection               //数据连接
	Metadata                     //元数据管理
	DataSecurity                 //数据安全
	DataQuality                  //数据质量
	DataProcessing               //数据加工
	DataUnderstand               //数据理解
	ILen                     int = iota
)

func (i Resource) ToInt32() int32 {
	return int32(i)
}

var SubResource = map[Resource]struct{}{
	UnpublishedBusinessModel:     {},
	UnpublishedBusinessForm:      {},
	UnpublishedBusinessFlowchart: {},
	UnpublishedBusinessIndicator: {},
}

func (i Resource) IsSubResource() bool {
	if _, exist := SubResource[i]; exist {
		return true
	}
	return false
}
