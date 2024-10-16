package v1

// ResourceObject 定义了被操作的资源对象
type ResourceObject interface {
	// GetName 返回资源的名称，用于生成审计日志的 Description
	GetName() string
}

// ResourceAPI 定义资源：接口
type ResourceAPI struct {
	// 接口 ID
	ID string `json:"id,omitempty"`
	// 接口名称
	Name string `json:"name,omitempty"`
	// 接口 Owner 的显示名称
	OwnerName string `json:"owner_name,omitempty"`
	// 接口所属主题的路径
	SubjectPath string `json:"subject_path,omitempty"`
	// 接口所属部门的路径
	DepartmentPath string `json:"department_path,omitempty"`
}

// GetName implements ResourceObject.
func (r *ResourceAPI) GetName() string {
	return r.Name
}

var _ ResourceObject = &ResourceAPI{}
