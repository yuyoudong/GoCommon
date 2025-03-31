package validation

import (
	"fmt"
	"math"

	task_center_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/task_center/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util/sets"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util/validation"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util/validation/field"
)

const (
	// 工单任务名称的长度限制
	WorkOrderNameLengthLimit = 128
	// 工单任务所属部门的长度限制
	WorkOrderDepartmentLengthLimit = 512
	// 工单任务执行次数的限制
	WorkOrderTaskExecutionCountLimit = math.MaxUint32
	// 工单任务采集数量的限制
	WorkOrderTaskCollectionQuantityLimit = math.MaxUint32
	// 工单任务数据源名称的长度限制
	WorkOrderTaskDatasourceLengthLimit = 128
	// 工单任务数据表的长度限制
	WorkOrderTaskDataTableLengthLimit = 128
	// 工单任务业务标准表的长度限制
	WorkOrderTaskBusinessStandardTableLengthLimit = 128
	// 工单任务的长度限制
	WorkOrderTaskReasonLengthLimit = 512
)

var supportedWorkOrderTaskStatuses = sets.New(
	task_center_v1.WorkOrderTaskRunning,
	task_center_v1.WorkOrderTaskCompleted,
	task_center_v1.WorkOrderTaskFailed,
)

// ValidateWorkOrderTaskCreate 验证工单任务，创建
func ValidateWorkOrderTaskCreate(task *task_center_v1.WorkOrderTask, fldPath *field.Path) (allErrs field.ErrorList) {
	if task.ID != "" {
		allErrs = append(allErrs, field.Forbidden(fldPath.Child("id"), ""))
	}
	if !task.CreatedAt.IsZero() {
		allErrs = append(allErrs, field.Forbidden(fldPath.Child("created_at"), ""))
	}
	if !task.UpdatedAt.IsZero() {
		allErrs = append(allErrs, field.Forbidden(fldPath.Child("updated_at"), ""))
	}
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.Name, fldPath.Child("name"), &validation.UTF8EncodedStringValidationOptions{LengthLimit: WorkOrderNameLengthLimit})...)
	allErrs = append(allErrs, validation.ValidateUUID(task.WorkOrderID, fldPath.Child("work_order_id"))...)
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.Department, fldPath.Child("department"), &validation.UTF8EncodedStringValidationOptions{LengthLimit: WorkOrderDepartmentLengthLimit})...)
	if task.ExecutionCount > WorkOrderTaskExecutionCountLimit {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("execution_count"), task.ExecutionCount, fmt.Sprintf("不能超过 %d", WorkOrderTaskExecutionCountLimit)))
	}
	if task.CollectionQuantity > WorkOrderTaskCollectionQuantityLimit {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("collection_quantity"), task.CollectionQuantity, fmt.Sprintf("不能超过 %d", WorkOrderTaskCollectionQuantityLimit)))
	}
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.Datasource, fldPath.Child("datasource"), &validation.UTF8EncodedStringValidationOptions{AllowEmpty: true, LengthLimit: WorkOrderTaskDatasourceLengthLimit})...)
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.DataTable, fldPath.Child("data_table"), &validation.UTF8EncodedStringValidationOptions{AllowEmpty: true, LengthLimit: WorkOrderTaskDataTableLengthLimit})...)
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.BusinessStandardTable, fldPath.Child("business_standard_table"), &validation.UTF8EncodedStringValidationOptions{AllowEmpty: true, LengthLimit: WorkOrderTaskBusinessStandardTableLengthLimit})...)
	if task.Status != "" {
		allErrs = append(allErrs, field.Forbidden(fldPath.Child("status"), ""))
	}
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.Reason, fldPath.Child("reason"), &validation.UTF8EncodedStringValidationOptions{LengthLimit: WorkOrderTaskReasonLengthLimit})...)
	return
}

// ValidateWorkOrderTaskUpdate 验证工单任务，更新
func ValidateWorkOrderTaskUpdate(task *task_center_v1.WorkOrderTask, fldPath *field.Path) (allErrs field.ErrorList) {
	allErrs = append(allErrs, validation.ValidateUUID(task.ID, fldPath.Child("id"))...)
	if !task.CreatedAt.IsZero() {
		allErrs = append(allErrs, field.Forbidden(fldPath.Child("created_at"), ""))
	}
	if !task.UpdatedAt.IsZero() {
		allErrs = append(allErrs, field.Forbidden(fldPath.Child("updated_at"), ""))
	}
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.Name, fldPath.Child("name"), &validation.UTF8EncodedStringValidationOptions{LengthLimit: WorkOrderNameLengthLimit})...)
	allErrs = append(allErrs, validation.ValidateUUID(task.WorkOrderID, fldPath.Child("work_order_id"))...)
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.Department, fldPath.Child("department"), &validation.UTF8EncodedStringValidationOptions{LengthLimit: WorkOrderDepartmentLengthLimit})...)
	if task.ExecutionCount > WorkOrderTaskExecutionCountLimit {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("execution_count"), task.ExecutionCount, fmt.Sprintf("不能超过 %d", WorkOrderTaskExecutionCountLimit)))
	}
	if task.CollectionQuantity > WorkOrderTaskCollectionQuantityLimit {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("collection_quantity"), task.CollectionQuantity, fmt.Sprintf("不能超过 %d", WorkOrderTaskCollectionQuantityLimit)))
	}
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.Datasource, fldPath.Child("datasource"), &validation.UTF8EncodedStringValidationOptions{LengthLimit: WorkOrderTaskDatasourceLengthLimit})...)
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.DataTable, fldPath.Child("data_table"), &validation.UTF8EncodedStringValidationOptions{LengthLimit: WorkOrderTaskDataTableLengthLimit})...)
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.BusinessStandardTable, fldPath.Child("business_standard_table"), &validation.UTF8EncodedStringValidationOptions{LengthLimit: WorkOrderTaskBusinessStandardTableLengthLimit})...)
	if !supportedWorkOrderTaskStatuses.Has(task.Status) {
		allErrs = append(allErrs, field.NotSupported(fldPath.Child("status"), task.Status, sets.List(supportedWorkOrderTaskStatuses)))
	}
	allErrs = append(allErrs, validation.ValidateUTF8EncodedString(task.Reason, fldPath.Child("reason"), &validation.UTF8EncodedStringValidationOptions{LengthLimit: WorkOrderTaskReasonLengthLimit})...)
	return
}
