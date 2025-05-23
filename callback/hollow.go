package callback

import (
	data_catalog_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/callback/data_catalog/v1"
	task_center_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/callback/task_center/v1"
)

// Hollow 代表空接口，无任何实际操作
type Hollow struct{}

// TaskCenterV1 implements Interface.
func (Hollow) TaskCenterV1() task_center_v1.Interface {
	return &task_center_v1.Hollow{}
}

// DataCatalogV1 implements Interface.
func (Hollow) DataCatalogV1() data_catalog_v1.Interface {
	return &data_catalog_v1.Hollow{}
}

var _ Interface = &Hollow{}
