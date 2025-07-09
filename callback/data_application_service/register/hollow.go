package register

// Hollow 代表空接口，无任何实际操作
type Hollow struct{}

// DataApplicationService implements Interface.
func (Hollow) DataApplicationService() DataApplicationServiceCallbackServiceClient {
	return &HollowDataApplicationServiceCallbackServiceClient{}
}

var _ Interface = &Hollow{}
