package base

import (
	"fmt"
	"os"
	"reflect"
)

const schema = `http://`

var Service *ServiceConfig

func init() {
	Service = &ServiceConfig{}
	Service.initService()
	Service.Init()
}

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
			fmt.Printf("key %v using exists env: %v", fieldTag, existEnvValue)
			sv.Field(i).SetString(existEnvValue)
		}
	}
}

type ServiceConfig struct {
	ConfigurationCenterHost string `env:"CONFIGURATION_CENTER_HOST"`
	BusinessGroomingHost    string `env:"BUSINESS_GROOMING_HOST"`
	TaskCenterHost          string `env:"TASK_CENTER_HOST"`
	DataCatalogHost         string `env:"DATA_CATALOG_HOST"`
	DataSubjectHost         string `env:"DATA_SUBJECT_HOST"`
	DataViewHost            string `env:"DATA_VIEW_HOST"`
	MetaDataHost            string `env:"METADATA_HOST"`
}

func (s *ServiceConfig) initService() {
	s.ConfigurationCenterHost = schema + "configuration-center:8133"
	s.BusinessGroomingHost = schema + "business-grooming:8123"
	s.TaskCenterHost = schema + "task-center:8143"
	s.ConfigurationCenterHost = schema + "configuration-center:8133"
	s.DataCatalogHost = schema + "data-catalog:8153"
	s.DataSubjectHost = schema + "data-subject:8123"
	s.DataViewHost = schema + "data-view:8123"
	s.MetaDataHost = schema + "metadata-manage:80"
}
