package configuration_center

import "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/enum"

type SourceType enum.Object

const NotClassified = "not_classified"

var (
	InfoSystem    = enum.New[SourceType](1, "info_system")
	DataWarehouse = enum.New[SourceType](2, "data_warehouse")
)

func SourceTypeStringToInt(sourceType string) int32 {
	return enum.ToInteger[SourceType](sourceType).Int32()
}
