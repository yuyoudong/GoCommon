package access_control

//go:generate go get golang.org/x/tools/cmd/stringer
//go:generate $GOPATH/bin/stringer -type=Resource
//go:generate go mod tidy
type Resource int32

const (
	BusinessDomain    Resource = 1 //业务域
	BusinessModel     Resource = 2 //主干业务
	BusinessForm      Resource = 3 //业务表
	BusinessFlowchart Resource = 4 //流程图
	BusinessIndicator Resource = 5 //指标

	UnpublishedBusinessModel     Resource = 6 //任务下主干业务 废弃
	UnpublishedBusinessForm      Resource = 7 //任务下业务表 废弃
	UnpublishedBusinessFlowchart Resource = 8 //任务下流程图 废弃
	UnpublishedBusinessIndicator Resource = 9 //任务下指标 废弃

	Project           Resource = 10 //项目
	Task              Resource = 11 //任务
	OperationLog      Resource = 12 //操作日志
	Flowchart         Resource = 13 //流水线
	Role              Resource = 14 //角色
	BusinessStructure Resource = 15 //业务架构

	BusinessStandard         Resource = 16 //业务标准
	BusinessKnowledgeNetwork Resource = 17 //业务知识网络
	DataAcquisition          Resource = 18 //数据采集
	DataConnection           Resource = 19 //数据连接
	Metadata                 Resource = 20 //元数据管理
	DataSecurity             Resource = 21 //数据安全
	DataQuality              Resource = 22 //数据质量
	DataProcessing           Resource = 23 //数据加工
	DataUnderstand           Resource = 24 //数据理解
	ILen                     int      = 24
)

func (i Resource) ToInt32() int32 {
	return int32(i)
}

var SubResource = map[Resource]struct{}{
	//UnpublishedBusinessModel:     {},
	//UnpublishedBusinessForm:      {},
	//UnpublishedBusinessFlowchart: {},
	//UnpublishedBusinessIndicator: {},
	BusinessModel:     {},
	BusinessForm:      {},
	BusinessFlowchart: {},
	BusinessIndicator: {},
}

func (i Resource) IsSubResource() bool {
	if _, exist := SubResource[i]; exist {
		return true
	}
	return false
}
