package data_catalog

type DataPushCreateReq struct {
	//基本信息
	Name                string `json:"name" binding:"required,TrimSpace,max=128"`                       // 数据推送模型名称
	Description         string `json:"description" binding:"TrimSpace,omitempty,max=300"`               // 描述
	ResponsiblePersonID string `json:"responsible_person_id" binding:"required,uuid"`                   // 责任人ID
	Channel             string `json:"channel" binding:"required,oneof=web share_apply catalog_report"` // 数据提供方法，不填默认是web
	//推送内容
	SourceDataSourceID string                 `json:"-"`                                               // 来源表所在的数据源ID
	SourceTableID      string                 `json:"-"`                                               // 来源视图的UUID
	SourceCatalogID    models.ModelID         `json:"source_catalog_id" binding:"required"`            // 来源视图编目的数据目录ID，冗余字段
	TargetDatasourceID string                 `json:"target_datasource_id" binding:"required,uuid"`    // 数据源（目标端）
	TargetTableID      string                 `json:"target_table_id" binding:"omitempty,uuid"`        // 目标表ID，视图的ID
	TargetTableName    string                 `json:"target_table_name"  binding:"required,max=255"`   //目标表名称
	SyncModelFields    []*SyncModelCheckField `json:"sync_model_fields" binding:"required,min=1,dive"` // 同步模型选定的字段
	FilterCondition    string                 `json:"filter_condition"   binding:"omitempty"`          // 过滤表达式，SQL后面的where条件
	//推送策略，目前不知道干啥的
	TransmitMode       int32  `json:"transmit_mode" binding:"required,oneof=1 2"`            // 传输模式，1 增量 ; 2 全量
	IncrementField     string `json:"increment_field" binding:"TrimSpace,omitempty,max=128"` // 增量字段，当推送类型选择增量时，选一个字段作为增量字段，（技术名称）
	IncrementTimeStamp int64  `json:"increment_timestamp" binding:"omitempty"`               // 增量时间戳值，单位毫秒；当推送类型选择增量时，该字段必填
	PrimaryKey         string `json:"primary_key" binding:"omitempty,uuid"`                  // 主键，视图字段的额UUID，当推送类型选择增量时，该字段必填
	//调度计划
	ScheduleStatus int32  `json:"schedule_status" binding:"required,oneof=0 1"`       // 推送状态，1启用，0禁用，不填默认是启用
	ScheduleType   string `json:"schedule_type" binding:"required,oneof=ONCE PERIOD"` // 调度计划:once一次性,timely定时
	ScheduleTime   string `json:"schedule_time" binding:"omitempty,LocalDateTime"`    // 调度时间，格式 2006-01-02 15:04:05;  空：立即执行；非空：定时执行
	ScheduleStart  string `json:"schedule_start" binding:"omitempty,LocalDate"`       // 计划开始日期, 格式 2006-01-02
	ScheduleEnd    string `json:"schedule_end" binding:"omitempty,LocalDate"`         // 计划结束日期, 格式 2006-01-02
	CrontabExpr    string `json:"crontab_expr" binding:"omitempty,cron"`              // linux crontab表达式, 5级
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

type UpdateReq struct {
	//基本信息
	ID                  models.ModelID `json:"id" uri:"id" query:"id" binding:"required"`
	Name                string         `json:"name" binding:"required,TrimSpace,max=128"`         // 数据推送模型名称
	Description         string         `json:"description" binding:"TrimSpace,omitempty,max=300"` // 描述
	ResponsiblePersonID string         `json:"responsible_person_id" binding:"required,uuid"`     // 责任人ID
	//推送内容
	SourceDataSourceID string                 `json:"-"`                                               // 来源表所在的数据源ID
	SourceTableID      string                 `json:"-"`                                               // 来源视图的UUID
	SourceCatalogID    models.ModelID         `json:"source_catalog_id" binding:"required"`            // 来源视图编目的数据目录ID，冗余字段
	TargetDatasourceID string                 `json:"target_datasource_id" binding:"required,uuid"`    // 数据源（目标端）
	TargetTableID      string                 `json:"target_table_id" binding:"omitempty,uuid"`        // 目标表ID，视图的ID
	TargetTableName    string                 `json:"target_table_name"  binding:"required,max=255"`   //目标表名称
	SyncModelFields    []*SyncModelCheckField `json:"sync_model_fields" binding:"required,min=1,dive"` // 同步模型选定的字段
	FilterCondition    string                 `json:"filter_condition"   binding:"omitempty"`          // 过滤表达式，SQL后面的where条件
	//推送策略，目前不知道干啥的
	TransmitMode       int32  `json:"transmit_mode" binding:"required,oneof=1 2"`            // 传输模式，1 增量 ; 2 全量
	IncrementField     string `json:"increment_field" binding:"TrimSpace,omitempty,max=128"` // 增量字段，当推送类型选择增量时，选一个字段作为增量字段，（技术名称）
	IncrementTimeStamp int64  `json:"increment_timestamp" binding:"omitempty"`               // 增量时间戳值，单位毫秒；当推送类型选择增量时，该字段必填
	PrimaryKey         string `json:"primary_key" binding:"omitempty,uuid"`                  // 主键，视图字段的额UUID，当推送类型选择增量时，该字段必填
	//调度计划
	ScheduleStatus int32  `json:"schedule_status" binding:"required,oneof=0 1"`       // 推送状态，1启用，0禁用，不填默认是启用
	ScheduleType   string `json:"schedule_type" binding:"required,oneof=ONCE PERIOD"` // 调度计划:once一次性,timely定时
	ScheduleTime   string `json:"schedule_time" binding:"omitempty,LocalDateTime"`    // 调度时间，格式 2006-01-02 15:04:05;  空：立即执行；非空：定时执行
	ScheduleStart  string `json:"schedule_start" binding:"omitempty,LocalDate"`       // 计划开始日期, 格式 2006-01-02
	ScheduleEnd    string `json:"schedule_end" binding:"omitempty,LocalDate"`         // 计划结束日期, 格式 2006-01-02
	CrontabExpr    string `json:"crontab_expr" binding:"omitempty,cron"`              // linux crontab表达式, 5级
}
