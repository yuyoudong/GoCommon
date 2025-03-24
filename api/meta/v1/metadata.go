package v1

import "github.com/google/uuid"

// 元数据
type Metadata struct {
	// ID
	ID uuid.UUID `json:"id,omitempty"`
	// 创建时间
	CreatedAt Time `json:"created_at,omitempty"`
	// 更新时间
	UpdatedAt Time `json:"updated_at,omitempty"`
	// 删除时间。删除时间。当用户请求优雅删除时，服务器会设置这个字段，并不是由
	// 用户直接设置。
	DeletedAt *Time `json:"deleted_at,omitempty"`
}
