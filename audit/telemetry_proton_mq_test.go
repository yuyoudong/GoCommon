package audit

import (
	"testing"
	"time"

	audit_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/test"
	msqclient "devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/proton-mq-go"
)

func TestTelemetryProtonMQ(t *testing.T) {
	info := &msqclient.ProtonMQInfo{
		Host:   test.ShouldGetenv(t, "TEST_HOST"),
		Port:   test.ShouldGetIntFromEnv(t, "TEST_PORT"),
		MQType: test.ShouldGetenv(t, "TEST_MQ_TYPE"),
		Auth: &msqclient.AuthOpts{
			Username:  test.ShouldGetenv(t, "TEST_AUTH_USERNAME"),
			Password:  test.ShouldGetenv(t, "TEST_AUTH_PASSWORD"),
			Mechanism: msqclient.Plain,
		},
	}

	logger, err := NewTelemetryLoggerForProtonMQInfo(info)
	if err != nil {
		t.Fatal(err)
	}

	t.Log("log to proton mq")
	logger.Info(
		audit_v1.OperationRegisterAPI,
		&audit_v1.ResourceAPI{ID: "SOURCE_ID", Name: "SOURCE_NAME", OwnerName: "SOURCE_OWNER_NAME", SubjectPath: "SOURCE_SUBJECT_PATH", DepartmentPath: "SOURCE_DEPARTMENT_PATH"},
		&audit_v1.ResourceAPI{ID: "TARGET_ID", Name: "TARGET_NAME", OwnerName: "TARGET_OWNER_NAME", SubjectPath: "TARGET_SUBJECT_PATH", DepartmentPath: "TARGET_DEPARTMENT_PATH"},
	)
	logger.Warn(
		audit_v1.OperationRegisterAPI,
		&audit_v1.ResourceAPI{ID: "SOURCE_ID", Name: "SOURCE_NAME", OwnerName: "SOURCE_OWNER_NAME", SubjectPath: "SOURCE_SUBJECT_PATH", DepartmentPath: "SOURCE_DEPARTMENT_PATH"},
		&audit_v1.ResourceAPI{ID: "TARGET_ID", Name: "TARGET_NAME", OwnerName: "TARGET_OWNER_NAME", SubjectPath: "TARGET_SUBJECT_PATH", DepartmentPath: "TARGET_DEPARTMENT_PATH"},
	)

	t.Log("wait for logging to proton mq")
	time.Sleep(time.Second * 10)
}
