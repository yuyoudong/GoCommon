package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/task_center"
	"fmt"
)

func (d *DrivenImpl) GetSandboxSampleInfo(ctx context.Context, sandboxID string) (*driven.SandboxSpaceDetail, error) {
	urlStr := fmt.Sprintf("%s/api/internal/task-center/v1/sandbox/%s", d.baseURL, sandboxID)
	return base.GET[*driven.SandboxSpaceDetail](ctx, d.httpClient, urlStr, nil)
}
