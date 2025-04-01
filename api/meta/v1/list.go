package v1

import (
	"net/url"
	"strconv"
)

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
	//
	// Deprecated: 各种资源分别定义排序参数
	Sort string `json:"sort,omitempty" form:"sort"`
	// 排序的方向
	//
	// Deprecated: 各种资源分别定义排序参数
	Direction Direction `json:"direction,omitempty" form:"direction"`
}

func (opts *ListOptions) MarshalQuery() (url.Values, error) {
	q := make(url.Values)

	if opts.Offset != 0 {
		q.Set("offset", strconv.Itoa(opts.Offset))
	}
	if opts.Limit != 0 {
		q.Set("offset", strconv.Itoa(opts.Limit))
	}
	if opts.Sort != "" {
		q.Set("sort", opts.Sort)
	}
	if opts.Direction != "" {
		q.Set("direction", string(opts.Direction))
	}

	return q, nil
}

func (opts *ListOptions) UnmarshalQuery(data url.Values) (err error) {
	for k, values := range data {
		for _, v := range values {
			switch k {
			case "offset":
				if opts.Offset, err = strconv.Atoi(v); err != nil {
					return
				}
			case "limit":
				if opts.Limit, err = strconv.Atoi(v); err != nil {
					return
				}
			case "sort":
				opts.Sort = v
			case "direction":
				opts.Direction = Direction(v)
			default:
				continue
			}
		}
	}
	return nil
}

// 排序方向
type Direction string

const (
	// 升序
	Ascending Direction = "asc"
	// 降序
	Descending Direction = "desc"
)
