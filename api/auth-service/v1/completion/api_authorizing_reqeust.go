package completion

import v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/auth-service/v1"

// CompleteAPIAuthorizingRequestSpec 补全 APIAuthorizingRequestSpec
func CompleteAPIAuthorizingRequestSpec(spec *v1.APIAuthorizingRequestSpec, requesterID string) {
	// 补全 RequesterID
	if spec.RequesterID == "" && requesterID != "" {
		spec.RequesterID = requesterID
	}
}
