package v1

import (
	"net/url"

	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

func Convert_V1_UserListOptions_To_url_Values(in *UserListOptions, out *url.Values) error {
	if err := meta_v1.Convert_v1_ListOptions_To_url_Values(&in.ListOptions, out); err != nil {
		return err
	}
	if in.Keyword != "" {
		out.Add("keyword", in.Keyword)
	}
	if in.DepartmentID != "" {
		out.Add("department_id", in.DepartmentID)
	}
	return nil
}

func Convert_url_Values_To_V1_UserListOptions(in *url.Values, out *UserListOptions) error {
	if err := meta_v1.Convert_url_Values_To_v1_ListOptions(in, &out.ListOptions); err != nil {
		return err
	}
	if values, ok := (*in)["keyword"]; ok && len(values) > 0 {
		if err := meta_v1.Convert_Slice_string_To_string(&values, &out.Keyword); err != nil {
			return err
		}
	} else {
		out.Keyword = ""
	}
	if values, ok := (*in)["department_id"]; ok && len(values) > 0 {
		if err := meta_v1.Convert_Slice_string_To_string(&values, &out.DepartmentID); err != nil {
			return err
		}
	} else {
		out.DepartmentID = ""
	}
	return nil
}
