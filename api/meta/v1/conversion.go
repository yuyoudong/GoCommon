package v1

import (
	"net/url"
	"strconv"
	_ "strings"
)

// url.Values -> ListOptions
func Convert_url_Values_To_v1_ListOptions(in *url.Values, out *ListOptions) error {
	if values, ok := map[string][]string(*in)["offset"]; ok && len(values) > 0 {
		if err := Convert_Slice_string_To_int(&values, &out.Offset); err != nil {
			return err
		}
	} else {
		out.Offset = 0
	}

	if values, ok := map[string][]string(*in)["limit"]; ok && len(values) > 0 {
		if err := Convert_Slice_string_To_int(&values, &out.Limit); err != nil {
			return err
		}
	} else {
		out.Limit = 0
	}
	if values, ok := map[string][]string(*in)["sort"]; ok && len(values) > 0 {
		if err := Convert_Slice_string_To_string(&values, &out.Sort); err != nil {
			return err
		}
	} else {
		out.Sort = ""
	}
	if values, ok := map[string][]string(*in)["direction"]; ok && len(values) > 0 {
		if err := Convert_Slice_string_To_v1_Direction(&values, &out.Direction); err != nil {
			return err
		}
	} else {
		out.Direction = ""
	}
	return nil
}

// []string -> v1.Direction
func Convert_Slice_string_To_v1_Direction(in *[]string, out *Direction) error {
	if len(*in) > 0 {
		*out = Direction((*in)[0])
	}
	return nil
}

// []string -> string
func Convert_Slice_string_To_string(in *[]string, out *string) error {
	if len(*in) == 0 {
		*out = ""
		return nil
	}
	*out = (*in)[0]
	return nil
}

// []string -> int
func Convert_Slice_string_To_int(in *[]string, out *int) error {
	if len(*in) == 0 {
		*out = 0
		return nil
	}
	str := (*in)[0]
	i, err := strconv.Atoi(str)
	if err != nil {
		return err
	}
	*out = i
	return nil
}
