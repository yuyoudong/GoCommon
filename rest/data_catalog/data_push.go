package data_catalog

type DataPushCreateReq struct {
	//基本信息
	Name                string `json:"name" binding:"required,TrimSpace,max=128"`         // 数据推送模型名称
	Description         string `json:"description" binding:"TrimSpace,omitempty,max=300"` // 描述
	ResponsiblePersonID string `json:"responsible_person_id" binding:"required,uuid"`     // 责任人ID
	//推送内容
	SourceTableID      string                 `json:"-"`                                             //来源视图的UUID
	SourceCatalogID    uint64                 `json:"catalog_id" binding:"required"`                 // 来源视图编目的数据目录ID，冗余字段
	TargetDatasourceID string                 `json:"target_datasource_id" binding:"required,uuid"`  // 数据源（目标端）
	TargetTableID      string                 `json:"target_table_id" binding:"required,uuid"`       // 目标表ID，视图的ID
	TargetTableName    string                 `json:"target_table_name"  binding:"required,max=255"` //目标表名称
	SyncModelFields    []*SyncModelCheckField `json:"sync_model_fields"`                             // 同步模型选定的字段
	FilterCondition    string                 `json:"filter_condition"   binding:"omitempty"`        // 过滤表达式，SQL后面的where条件
	//推送策略
	TransmitMode       int32  `json:"transmit_mode" binding:"required,oneof=1 2"`            // 传输模式(1 增量 ; 2 全量)
	IncrementField     string `json:"increment_field" binding:"TrimSpace,omitempty,max=128"` // 当推送类型选择增量时，选一个字段作为增量字段，（技术名称）
	IncrementTimeStamp int64  `json:"increment_timestamp" binding:"omitempty"`               // 当推送类型选择增量时，展示该字段
	//调度计划
	ScheduleType  string `json:"schedule_type" binding:"required,oneof=ONCE PERIOD"` // 调度计划:once一次性,timely定时
	ScheduleTime  int64  `json:"schedule_time"`                                      // 调度时间，0立即执行，>0 定时
	ScheduleStart int64  `json:"schedule_start"`                                     // 计划开始日期, 时间戳, 毫秒
	ScheduleEnd   int64  `json:"schedule_end"`                                       // 计划结束日期, 时间戳, 毫秒
	CrontabExpr   string `json:"crontab_expr"`                                       // linux crontab表达式, 5级
}

type SyncModelCheckField struct {
	SourceFieldID string `json:"source_field_id" binding:"required,uuid"` // 来源字段的ID
	BusinessName  string `json:"business_name"`                           // 来源字段的列业务名称，和目标字段公用
	//下面是可以修改的信息，也就是目标字段信息
	PrimaryKey    bool   `json:"primary_key"`    // 是不是主键
	TechnicalName string `json:"technical_name"` // 列技术名称
	DataType      string `json:"data_type"`      // 数据类型
	DataLength    int32  `json:"data_length"`    // 数据长度
	Precision     int    `json:"precision"`      // 数据精度
	Comment       string `json:"comment"`        // 字段注释
	IsNullable    string `json:"is_nullable"`    // 是否为空
}
