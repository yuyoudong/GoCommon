package impl

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"testing"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/common"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	_ "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/rest"
)

func TestMain(m *testing.M) {
	// Initialize the logger, otherwise logging will panic.
	log.InitLogger(zapx.LogConfigs{}, &common.TelemetryConf{})

	m.Run()
}

func TestGetUser(t *testing.T) {
	d := &ConfigurationCenterDriven{
		baseURL: "https://10.4.109.181",
		client:  &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}},
	}

	ctx := context.WithValue(context.Background(), interception.Token, "Bearer ory_at_9ltVy32AYfVvMvB1BXoiZd6Pfl-r2_VXHWjDoeXX1Zk.VTbwn_wFjji4w7CQHny66afjUb0rlrQ6ljNR9I97Ggc")

	u, err := d.GetUser(ctx, "8455927c-1197-11ef-b3c3-7ab5ba133de2", configuration_center.GetUserOptions{
		Fields: []configuration_center.Field{configuration_center.FieldParentDeps},
	})
	if err != nil {
		t.Fatal(err)
	}

	j, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("user: %s", j)
}
