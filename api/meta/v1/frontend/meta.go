package frontend

import (
	"github.com/google/uuid"

	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// 元数据，包含创建、更新、删除这个数据的用户的 ID
type MetadataWithOperator struct {
	meta_v1.Metadata
	// 创建人
	CreatedBy ReferenceWithName
	// 更新人
	UpdatedBy ReferenceWithName
	// 删除人。当用户请求优雅删除时，服务器会设置这个字段，并不是由用户直接设
	// 置。
	DeletedBy *ReferenceWithName
}

type ReferenceWithName struct {
	ID   uuid.UUID `json:"id,omitempty"`
	Name string    `json:"name,omitempty"`
}
