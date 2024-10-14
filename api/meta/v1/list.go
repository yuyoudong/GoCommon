package v1

type List[T any] struct {
	// 对象列表
	Entries []T `json:"entries"`
	// 总数量
	TotalCount int `json:"total_count"`
}

type ListOptions struct {
	// 页码，从 1 开始
	Offset int `json:"offset,omitempty" form:"offset"`
	// 每页显示的数量
	Limit int `json:"limit,omitempty" form:"limit"`
	// 排序所用字段
	Sort string `json:"sort,omitempty" form:"sort"`
	// 排序的方向
	Direction Direction `json:"direction,omitempty" form:"direction"`
}

// 排序方向
type Direction string

const (
	// 升序
	Ascending Direction = "asc"
	// 降序
	Descending Direction = "desc"
)
