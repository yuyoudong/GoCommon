package mock

import (
	"go.uber.org/mock/gomock"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
)

type MockDrivenSpec struct {
	GetAppsByAccountId MockDriven_GetAppsByAccountIdSpec
}

type MockDriven_GetAppsByAccountIdSpec struct {
	Times int
	// args
	ID string
	// return
	APP MockAPPSpec
	Err error
}

type MockAPPSpec struct {
	ID string
}

func SetMockDriven(r *MockDrivenMockRecorder, spec *MockDrivenSpec) {
	SetMockDriven_GetAppsByAccountId(r, &spec.GetAppsByAccountId)
}

func SetMockDriven_GetAppsByAccountId(r *MockDrivenMockRecorder, spec *MockDriven_GetAppsByAccountIdSpec) {
	var app configuration_center.Apps
	SetMockAPP(&app, &spec.APP)

	call := r.GetAppsByAccountId(gomock.Not(nil), spec.ID)
	call.Times(spec.Times)
	call.Return(&app, spec.Err)
}

func SetMockAPP(app *configuration_center.Apps, spec *MockAPPSpec) {
	app.ID = spec.ID
}
