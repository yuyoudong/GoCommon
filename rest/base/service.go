package base

import (
	"fmt"
	"os"
	"reflect"
	"strings"
)

const schema = `http://`

var Service *ServiceConfig

func init() {
	Service = &ServiceConfig{}
	Service.initService()
	Service.Init()
}

// Init 初始化服务注册，省去了诸多服务名的注册，更新chart的麻烦
func (s *ServiceConfig) Init() {
	st := reflect.TypeOf(s)
	st = st.Elem()
	sv := reflect.ValueOf(s)
	sv = sv.Elem()

	for i := 0; i < st.NumField(); i++ {
		fieldType := st.Field(i)
		fieldTag := fieldType.Tag.Get("env")
		if fieldTag == "" {
			panic("missing service env tag")
		}
		//设置环境变量
		existEnvValue := os.Getenv(fieldTag)
		if existEnvValue != "" {
			existEnvValue = fixSchema(existEnvValue)
			fmt.Printf("key %v using exists env: %v\n", fieldTag, existEnvValue)
			sv.Field(i).SetString(existEnvValue)
		}
	}
}

// ServiceConfig 服务地址注册
type ServiceConfig struct {
	AuthServiceHost            string `env:"AUTH_SERVICE_HOST"`
	UserMgnHost                string `env:"USER_MANAGE_HOST"`
	HydraAdminHost             string `env:"HYDRA_HOST"`
	HydraPublicHost            string `env:"HYDRA_PUBLIC_HOST"`
	ConfigurationCenterHost    string `env:"CONFIGURATION_CENTER_HOST"`
	BusinessGroomingHost       string `env:"BUSINESS_GROOMING_HOST"`
	IndicatorManagement        string `env:"INDICATOR_MANAGEMENT_HOST"`
	TaskCenterHost             string `env:"TASK_CENTER_HOST"`
	DataCatalogHost            string `env:"DATA_CATALOG_HOST"`
	DataSubjectHost            string `env:"DATA_SUBJECT_HOST"`
	DataViewHost               string `env:"DATA_VIEW_HOST"`
	MetaDataHost               string `env:"METADATA_HOST"`
	DataApplicationServiceHost string `env:"DATA_APPLICATION_SERVICE_HOST"`
	StandardizationHost        string `env:"STANDARDIZATION_HOST"`
	WorkFlowRestHost           string `env:"WORKFLOW_REST_HOST"`
	DocAuditRestHost           string `env:"DOC_AUDIT_REST_HOST"`
	// AnyRobot host, such as https://anyrobot.example.org
	AnyRobotHost      string `env:"ANYROBOT_HOST"`
	VirtualEngineHost string `env:"VIRTUAL_ENGINE_HOST"`
	AfSailorHost      string `env:"AF_SAILOR_HOST"`
	BasicBigDataHost  string `env:"BASIC_BIGDATA_HOST"`
}

func (s *ServiceConfig) initService() {
	s.AuthServiceHost = schema + "auth-service:8155"
	s.UserMgnHost = schema + "user-management-private:30980"
	s.HydraAdminHost = schema + "hydra-admin:4445"
	s.HydraPublicHost = schema + "hydra-public:4444"
	s.ConfigurationCenterHost = schema + "configuration-center:8133"
	s.BusinessGroomingHost = schema + "business-grooming:8123"
	s.TaskCenterHost = schema + "task-center:8143"
	s.DataCatalogHost = schema + "data-catalog:8153"
	s.DataSubjectHost = schema + "data-subject:8123"
	s.DataViewHost = schema + "data-view:8123"
	s.MetaDataHost = schema + "af-vega-metadata:80"
	s.IndicatorManagement = schema + "indicator-management:8213"
	s.DataApplicationServiceHost = schema + "data-application-service:8156"
	s.StandardizationHost = schema + "standardization:80"
	s.WorkFlowRestHost = schema + "workflow-rest:9800"
	s.DocAuditRestHost = schema + "doc-audit-rest:9800"
	s.VirtualEngineHost = schema + "af-vega-gateway:8099"
	s.AfSailorHost = schema + "af-sailor:9797"
	s.BasicBigDataHost = schema + "basic-bigdata-service:8287"
}

func fixSchema(s string) string {
	if strings.HasPrefix(s, schema) {
		return s
	}
	return schema + s
}

func Removechema(s string) string {
	if strings.HasPrefix(s, schema) {
		return strings.TrimPrefix(s, schema)
	}
	return s
}
