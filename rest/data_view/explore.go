package data_view

// region 视图探查结果

type ExploreReportResp struct {
	ExploreTime         int64                 `json:"explore_time,omitempty"` // 探查时间
	Overview            *ReportOverview       `json:"overview,omitempty"`     // 总览信息
	ExploreViewDetails  []*RuleResult         `json:"explore_view_details"`   // 视图级探查结果详情
	ExploreFieldDetails []*ExploreFieldDetail `json:"explore_field_details"`  // 字段级探查结果详情
}

type ReportOverview struct {
	DimensionScores
}

type RuleResult struct {
	RuleId          string `json:"rule_id"`          // 规则ID
	RuleName        string `json:"rule_name"`        // 规则名称
	RuleDescription string `json:"rule_description"` // 规则描述
	Dimension       string `json:"dimension"`        // 维度属性 0准确性,1及时性,2完整性,3唯一性，4一致性,5规范性
	Result          string `json:"result"`           // 规则输出结果 []any规则输出列级结果
	InspectedCount  int64  `json:"inspected_count"`  // 检测数据量
	IssueCount      int64  `json:"issue_count"`      // 问题数据量
	DimensionScores
}

type DimensionScores struct {
	CompletenessScore    *float64 `json:"completeness_score"`    // 完整性维度评分，缺省为NULL
	UniquenessScore      *float64 `json:"uniqueness_score"`      // 唯一性维度评分，缺省为NULL
	StandardizationScore *float64 `json:"standardization_score"` // 规范性维度评分，缺省为NULL
	AccuracyScore        *float64 `json:"accuracy_score"`        // 准确性维度评分，缺省为NULL
	ConsistencyScore     *float64 `json:"consistency_score"`     // 一致性维度评分，缺省为NULL
}

type RuleConfig struct {
	UpdatePeriod *string `json:"update_period" form:"update_period" binding:"omitempty,oneof=day week month quarter half_a_year year"`
}

type GetBusinessUpdateTimeResp struct {
	FieldID            string `json:"field_id"`             // 业务更新字段id
	FieldBusinessName  string `json:"field_business_name"`  // 业务更新字业务名称
	BusinessUpdateTime string `json:"business_update_time"` // 业务更新时间
}

type ViewExploreDetail struct {
	UniquenessScore      *float64 `json:"uniqueness_score"`      // 唯一性分数
	CompletenessScore    *float64 `json:"completeness_score"`    // 完整性分数
	AccuracyScore        *float64 `json:"accuracy_score"`        // 准确性分数
	StandardizationScore *float64 `json:"standardization_score"` // 规范性维度评分，缺省为NULL
	ConsistencyScore     *float64 `json:"consistency_score"`     // 一致性分数
	TimelinessScore      *float64 `json:"timeliness_score"`      // 及时性分数
}

type ExploreFieldDetail struct {
	FieldId  string        `json:"field_id"`  // 字段id
	CodeInfo string        `json:"code_info"` // 码表信息
	Details  []*RuleResult `json:"details"`   // 规则结果明细（仅返回部分需要呈现的字段规则输出结果）
	DimensionScores
}
