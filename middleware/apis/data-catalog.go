package apis

func init() {
	Append(&MenuResource{
		Path:     "/api/data-catalog/v1/data-catalog/feedback",
		Method:   "POST",
		Resource: "dataContent",
		Action:   "管理",
	})
}
