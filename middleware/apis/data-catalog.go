package apis

func init() {
	Append(&MenuResource{
		Path:     "/api/data-catalog/v1/data-catalog/feedback",
		Method:   "POST",
		Resource: "管理资源目录",
		Action:   "管理",
	})
}
