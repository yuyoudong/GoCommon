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
	WorkOrderNameLengthLimit             = 128
	WorkOrderDepartmentLengthLimit       = 512
	WorkOrderTaskExecutionCountLimit     = math.MaxUint32
	WorkOrderTaskCollectionQuantityLimit = math.MaxUint32
)

var supportedWorkOrderTaskStatuses = sets.New(
	task_center_v1.WorkOrderTaskCompleted,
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
	if task.Status != "" {
		allErrs = append(allErrs, field.Forbidden(fldPath.Child("status"), ""))
	}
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
	if !supportedWorkOrderTaskStatuses.Has(task.Status) {
		allErrs = append(allErrs, field.NotSupported(fldPath.Child("status"), task.Status, sets.List(supportedWorkOrderTaskStatuses)))
	}
	return
}
