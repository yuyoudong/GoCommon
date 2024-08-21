package audit

import "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/common"

// Config holds on the attributes that can be passed on to a Logger on
// initialization.
type Config struct {
	// Service information.
	ServiceInfo ServiceInfo `json:"service_info,omitempty"`
	// Whether to enable the logger
	Enabled bool `json:"enabled,omitempty"`
	// The reporting address of the recorded logs.
	Endpoint string `json:"endpoint,omitempty"`
}

// ServiceInfo contains service instance's name, version and instance id.
type ServiceInfo struct {
	// Service name
	Name string `json:"name,omitempty"`
	// Service version
	Version string `json:"version,omitempty"`
	// Service instance id
	Instance string `json:"instance,omitempty"`
}

// NewConfigForTelemetryConfig returns a audit log config created from telemetry
// config.
func NewConfigForTelemetryConfig(config *common.TelemetryConf) *Config {
	return &Config{
		ServiceInfo: ServiceInfo{
			Name:    config.ServerName,
			Version: config.ServerVersion,
		},
		Enabled:  config.AuditEnabled,
		Endpoint: config.AuditUrl,
	}
}
