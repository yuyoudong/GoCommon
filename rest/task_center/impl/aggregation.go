package impl

import (
	"context"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/task_center"
)

// GetStandardFormAggregationInfo  获取业务标准表的归集信息,  待对接好再补上这个方法
func (d *DrivenImpl) GetStandardFormAggregationInfo(ctx context.Context, formID string) (*driven.StandardFormAggregationInfo, error) {
	return &driven.StandardFormAggregationInfo{}, nil
}
