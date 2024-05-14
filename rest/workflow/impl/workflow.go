package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/workflow"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"fmt"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
	"net/http"
)

type WorkflowDriven struct {
	baseURL string
	client  *http.Client
}

func NewWorkflowDriven(client *http.Client, workflowUrl string) workflow.WorkflowDriven {
	return &WorkflowDriven{
		client:  client,
		baseURL: workflowUrl,
	}
}

func (c *WorkflowDriven) GetAuditProcessDefinition(ctx context.Context, procDefKey string) (res *workflow.ProcessDefinitionGetRes, err error) {
	errorMsg := "WorkFlowDriven GetAuditProcessDefinition "

	urlStr := fmt.Sprintf("%s/api/workflow-rest/v1/process-definition/%s", c.baseURL, procDefKey)

	log.Infof(errorMsg+" url:%s \n", urlStr)

	statusCode, body, err := base.GetWithToken(ctx, errorMsg, urlStr, c.client)
	if err != nil {
		return nil, err
	}

	if statusCode != http.StatusOK {
		return nil, base.StatusCodeNotOK(errorMsg, statusCode, body)
	}

	res = &workflow.ProcessDefinitionGetRes{}
	if err = jsoniter.Unmarshal(body, &res); err != nil {
		log.Error(errorMsg+" json.Unmarshal error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err.Error())
	}
	return res, nil
}
