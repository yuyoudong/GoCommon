package v1

import (
	"net/url"

	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// 指标维度规则
type IndicatorDimensionalRule struct {
	// 元数据
	meta_v1.Metadata `json:"metadata,omitempty"`
	// 指标维度规则的内容
	Spec IndicatorDimensionalRuleSpec `json:"spec,omitempty"`
}

// 指标维度规则，复用 Rule
type IndicatorDimensionalRuleSpec struct {
	// 维度规则所属指标的 ID
	IndicatorID string `json:"indicator_id,omitempty"`
	// 规则
	Rule
}

// 指标维度规则列表
type IndicatorDimensionalRuleList meta_v1.List[IndicatorDimensionalRule]

// 获取指标维度规则列表的选项
type IndicatorDimensionalRuleListOptions struct {
	meta_v1.ListOptions
	// 未指定且非空时返回属于指定指标的维度规则
	IndicatorID string `json:"indicator_id,omitempty"`
}

func (opts *IndicatorDimensionalRuleListOptions) MarshalQuery() (url.Values, error) {
	q, err := opts.ListOptions.MarshalQuery()
	if err != nil {
		return nil, err
	}

	if opts.IndicatorID != "" {
		q.Set("indicator_id", opts.IndicatorID)
	}

	return q, nil
}

func (opts *IndicatorDimensionalRuleListOptions) UnmarshalQuery(data url.Values) (err error) {
	if err = opts.ListOptions.UnmarshalQuery(data); err != nil {
		return
	}
	for k, values := range data {
		for _, v := range values {
			switch k {
			// 指标维度规则所属的指标 ID
			case "indicator_id":
				opts.IndicatorID = v
			default:
				continue
			}
		}
	}
	return
}
