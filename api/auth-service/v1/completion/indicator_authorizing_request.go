package completion

import v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/auth-service/v1"

// CompleteIndicatorAuthorizingRequestSpec 补全 IndicatorAuthorizingRequestSpec
func CompleteIndicatorAuthorizingRequestSpec(spec *v1.IndicatorAuthorizingRequestSpec, requesterID string) {
	// 补全 RequesterID
	if spec.RequesterID == "" && requesterID != "" {
		spec.RequesterID = requesterID
	}
}
