package audit

import (
	"encoding/json"
	"net"
	"strings"
	"testing"

	"github.com/IBM/sarama"
	"github.com/stretchr/testify/require"

	audit_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/test"
)

func TestKafka(t *testing.T) {
	// testdata
	var (
		addresses = strings.Split(test.ShouldGetenv(t, "TEST_ADDRESSES"), ",")
		user      = test.ShouldGetenv(t, "TEST_USER")
		password  = test.ShouldGetenv(t, "TEST_PASSWORD")
	)

	config := sarama.NewConfig()

	config.Net.SASL.Enable = true
	config.Net.SASL.Mechanism = sarama.SASLTypePlaintext
	config.Net.SASL.User = user
	config.Net.SASL.Password = password
	config.Net.SASL.Handshake = true

	config.Producer.Return.Successes = true

	p, err := sarama.NewSyncProducer(addresses, config)
	require.NoError(t, err)

	logger := NewKafka(p).WithOperator(audit_v1.Operator{
		Type:       audit_v1.OperatorAuthenticatedUser,
		ID:         "01936751-76f4-7d80-888f-382c08bc2a4c",
		Name:       "博麗 霊夢",
		Department: []audit_v1.Department{{ID: "01936752-9931-7cc2-9b02-1e528b94aac6", Name: "東方幻想鄉/博麗神社"}},
		Agent:      audit_v1.Agent{Type: audit_v1.AgentWeb, IP: net.ParseIP("10.4.37.39")},
	})

	logger.Info(audit_v1.OperationGenerateAPI, resourceObject{"id": "0193674c-d6cb-7554-99a6-d9b9b5840d5f", "name": "角色", "owner_name": "Remilia Scarlet", "department_path": "東方幻想鄉/紅魔館"})
	logger.Info(audit_v1.OperationDeleteAPI, resourceObject{"id": "0193674c-d6cb-7554-99a6-d9b9b5840d5f", "name": "角色"})
	logger.Info(audit_v1.OperationCreateIndicator, resourceObject{"id": 12450, "name": "角色的平均年龄", "owner_name": "Flandre Scarlet", "department_name_path": "東方幻想鄉/紅魔館"})
	logger.Info(audit_v1.OperationDeleteIndicator, resourceObject{"id": 12450, "name": "角色的平均年龄"})
}

// 仅用于测试
type resourceObject map[string]any

// GetDetail implements v1.ResourceObject.
func (r resourceObject) GetDetail() json.RawMessage {
	d, _ := json.Marshal(r)
	return d
}

// GetName implements v1.ResourceObject.
func (r resourceObject) GetName() string {
	n, ok := r["name"].(string)
	if !ok {
		return ""
	}
	return n
}

var _ audit_v1.ResourceObject = resourceObject{}
