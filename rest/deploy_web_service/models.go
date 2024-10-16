package deploywebservice

// GetLicenseRes 获取授权码详情的响应值对象
type GetLicenseRes struct {
	AnyFabric []*LicenseInfo `json:"anyfabric"`
	AnyRobot  []*LicenseInfo `json:"anyrobot"`
	AnyShare  []*LicenseInfo `json:"anyshare"`
}

// LicenseInfo 授权信息结构体
type LicenseInfo struct {
	ActiveTime   string `json:"active_time"`   // 授权激活时间
	AuthType     string `json:"auth_type"`     // 授权类型
	Authorized   string `json:"authorized"`    // 授权数
	EndTime      string `json:"end_time"`      // 授权结束时间
	ExpiredDay   string `json:"expired_day"`   // 授权过期天数
	License      string `json:"license"`       // 授权码
	Model        string `json:"model"`         // 授权型号
	ProductModel string `json:"product_model"` // 产品型号
	Status       string `json:"status"`        // 当前状态
	Type         string `json:"type"`          // 授权类型
}
