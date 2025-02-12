package basic_bigdata_service

import (
	"context"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/enum"
)

type Driven interface {
	// 上传文件
	Upload(ctx context.Context, req *UploadReq) (res *UploadRes, err error)
	// 删除文件
	Delete(ctx context.Context, req *DeleteReq) (err error)
	// 查询文件列表
	Query(ctx context.Context, req *QueryReq) (res *QueryRes, err error)
	// 下载文件
	Download(ctx context.Context, req *DownloadReq) (res *DownloadRes, err error)
}

type UploadReq struct {
	Name            string `json:"name"`
	Type            string `json:"type"`
	RelatedObjectID string `json:"related_object_id"`
	OssID           string `json:"oss_id"`  // 此项不为空则用它下载文件
	Content         []byte `json:"content"` // OssID为空时此项生效f
}

type UploadRes struct {
	OssID string `json:"oss_id"`
}

type DownloadReq struct {
	ID    string `form:"id"`
	OssID string `form:"oss_id"`
}

type DeleteReq struct {
	ID string `uri:"id"`
}

type QueryReq struct {
	Type             string   `json:"type"`                                                                                       // 文件类型
	IDs              []string `json:"ids"`                                                                                        // ID列表
	RelatedObjectIDs []string `json:"related_object_ids"`                                                                         // 关联对象ID列表
	PageNum          int      `json:"offset" form:"offset,default=1" binding:"omitempty,min=1" default:"1"  example:"1"`          // 页码，默认1
	PageSize         int      `json:"limit" form:"limit,default=12" binding:"omitempty,min=1,max=120" default:"12"  example:"12"` // 每页大小，默认12
}

type FileInfo struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Type            string `json:"type"`
	RelatedObjectID string `json:"related_object_id"`
	ExportOssID     string `json:"export_oss_id"`
	PreviewOssID    string `json:"preview_oss_id"`
	CreateAt        int    `json:"create_at"`
}

type QueryRes struct {
	TotalCount int         `json:"total_count"`
	Entries    []*FileInfo `json:"entries"`
}

type DownloadRes struct {
	Name    string
	Content []byte
}

// [办公文档文件类型]
type EnumOfficeDocumentFileType enum.Object

var (
	EnumStandardSpecification      = enum.New[EnumOfficeDocumentFileType](1, "standard_spec", "标准规范")
	EnumThreeDefinedResponsibility = enum.New[EnumOfficeDocumentFileType](2, "3_def_response", "三定职责")
	EnumConstructionBasis          = enum.New[EnumOfficeDocumentFileType](3, "construct_basis", "建设依据")
	EnumConstructionContent        = enum.New[EnumOfficeDocumentFileType](4, "construct_content", "建设内容")
) // [/]
