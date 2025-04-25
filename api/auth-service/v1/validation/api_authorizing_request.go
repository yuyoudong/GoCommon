package validation

import (
	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/auth-service/v1"
	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util/sets"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util/validation/field"
)

func ValidateAPIAuthorizingRequestCreate(req *v1.APIAuthorizingRequest) (allErrs field.ErrorList) {
	allErrs = append(allErrs, validateAPIAuthorizingRequestSpecCreate(&req.Spec, field.NewPath("spec"))...)
	return
}

// api 所支持的 action
var supportedAPIActions = sets.New(v1.ActionRead)

const apiAuthorizingRequestSpecReasonMaxLength = 800

func validateAPIAuthorizingRequestSpecCreate(spec *v1.APIAuthorizingRequestSpec, fldPath *field.Path) (allErrs field.ErrorList) {
	allErrs = append(allErrs, validateRequiredUUID(spec.ID, fldPath.Child("id"))...)

	// 多条权限的过期时间应该一样
	var expiredAt *meta_v1.Time
	if len(spec.Policies) == 0 {
		allErrs = append(allErrs, field.Required(fldPath.Child("policies"), ""))
	} else {
		expiredAt = spec.Policies[0].ExpiredAt
	}
	for i, p := range spec.Policies {
		allErrs = append(allErrs, validateSubjectPolicy(&p, fldPath.Child("policies").Index(i), &validateSubjectPolicyOptions{supportedActions: supportedAPIActions})...)
		allErrs = append(allErrs, ValidateSubjectTypeAndObjectType(p.Type, v1.ObjectAPI, fldPath.Child("policies").Index(i).Child("subject_type"))...)
		if !p.ExpiredAt.Equal(expiredAt) {
			allErrs = append(allErrs, field.Invalid(fldPath.Child("policies").Index(i).Child("expired_at"), p.ExpiredAt, "different from the first"))
		}
	}

	// requester_id
	allErrs = append(allErrs, validateRequiredUUID(spec.RequesterID, fldPath.Child("requester_id"))...)

	// reason
	allErrs = append(allErrs, validateUTF8EncodedStringWithMaxLength(spec.Reason, apiAuthorizingRequestSpecReasonMaxLength, fldPath.Child("reason"))...)

	return
}
