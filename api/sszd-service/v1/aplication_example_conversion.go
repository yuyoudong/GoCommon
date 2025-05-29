package v1

import (
	"net/url"

	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// url.Values -> v1.ApplicationExampleListOptions
func Convert_url_Values_To_v1_ApplicationExampleListOptions(in *url.Values, out *ApplicationExampleListOptions) error {
	if err := meta_v1.Convert_url_Values_To_v1_ListOptions(in, &out.ListOptions); err != nil {
		return err
	}

	if values, ok := map[string][]string(*in)["source"]; ok && len(values) > 0 {
		if err := meta_v1.Convert_Slice_string_To_generic_string(&values, &out.Source); err != nil {
			return err
		}
	} else {
		out.Source = ""
	}

	if values, ok := map[string][]string(*in)["name"]; ok && len(values) > 0 {
		if err := meta_v1.Convert_Slice_string_To_string(&values, &out.Name); err != nil {
			return err
		}
	} else {
		out.Name = ""
	}

	if values, ok := map[string][]string(*in)["status"]; ok && len(values) > 0 {
		if err := meta_v1.Convert_Slice_string_To_generic_string(&values, &out.Status); err != nil {
			return err
		}
	} else {
		out.Status = ""
	}

	if values, ok := map[string][]string(*in)["department_id"]; ok && len(values) > 0 {
		if err := meta_v1.Convert_Slice_string_To_string(&values, &out.DepartmentID); err != nil {
			return err
		}
	} else {
		out.DepartmentID = ""
	}

	return nil
}
