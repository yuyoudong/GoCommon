package impl

import (
	"context"
	"fmt"
	"net/http"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/basic_bigdata_service"
)

type driven struct {
	baseURL    string
	httpClient *http.Client
}

func NewDriven(client *http.Client) basic_bigdata_service.Driven {
	return &driven{
		baseURL:    base.Service.BasicBigDataHost,
		httpClient: client,
	}
}

// 上传文件
func (d *driven) Upload(ctx context.Context, req *basic_bigdata_service.UploadReq) (res *basic_bigdata_service.UploadRes, err error) {
	url := fmt.Sprintf("%s/api/internal/v1/file-management/upload", d.baseURL)
	res, err = base.Call[*basic_bigdata_service.UploadRes](ctx, d.httpClient, http.MethodPost, url, req)
	return
}

// 删除文件
func (d *driven) Delete(ctx context.Context, req *basic_bigdata_service.DeleteReq) (err error) {
	url := fmt.Sprintf("%s/api/internal/v1/file-management/%s", d.baseURL, req.ID)
	_, err = base.Call[any](ctx, d.httpClient, http.MethodDelete, url, nil)
	return
}

// 查询文件列表
func (d *driven) Query(ctx context.Context, req *basic_bigdata_service.QueryReq) (res *basic_bigdata_service.QueryRes, err error) {
	url := fmt.Sprintf("%s/api/internal/v1/file-management/list", d.baseURL)
	res, err = base.Call[*basic_bigdata_service.QueryRes](ctx, d.httpClient, http.MethodPost, url, req)
	return
}

// 下载文件
func (d *driven) Download(ctx context.Context, req *basic_bigdata_service.DownloadReq) (res *basic_bigdata_service.DownloadRes, err error) {
	url := fmt.Sprintf("%s/api/internal/v1/file-management?id=%s&oss_id=%s", d.baseURL, req.ID, req.OssID)
	res, err = base.Call[*basic_bigdata_service.DownloadRes](ctx, d.httpClient, http.MethodGet, url, req)
	return
}
