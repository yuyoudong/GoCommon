package v1

type List[T any] struct {
	// 对象列表
	Entries []T `json:"entries"`
	// 总数量
	TotalCount int `json:"total_count"`
}
