package audit

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	audit_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/test"
	ar_cipters "devops.aishu.cn/AISHUDevOps/AnyRobot/_git/DE_IngestPkg/pkg/cipters"
	ar_crypto "devops.aishu.cn/AISHUDevOps/AnyRobot/_git/DE_go-lib/crypto"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/v2/cipters"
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

var anyrobotAESKey = []byte("46EBA22EF5204DD5B110A1F730513965")

var anyrobotIngestAESKey = []byte("6569736f6f636f6d") // NjU2OTczNmY2ZjYzNmY2ZA

// 取前 16 字节作为 AES 密钥，如果输入超过 16 字节，则从第 17 字节开始与密钥异或
// 直至输入结束或超过 AES 密钥长度
func genAESKey(key []byte) []byte {
	var genKey = make([]byte, 16)
	copy(genKey, key)
	for i := 16; i < len(key); {
		for j := 0; j < 16 && i < len(key); j, i = j+1, i+1 {
			genKey[j] ^= key[i]
		}
	}
	return genKey
}

func blockEncrypt(block cipher.Block, plain []byte) (secret []byte) {
	if r := len(plain) % block.BlockSize(); r != 0 {
		plain = append(plain, make([]byte, block.BlockSize()-r)...)
	}

	secret = make([]byte, len(plain))

	for i := 0; i < len(plain)/block.BlockSize(); i++ {
		a := i * block.BlockSize()
		b := a + block.BlockSize()
		block.Encrypt(secret[a:b], plain[a:b])
	}

	return
}

// 使用 AES-ECB 加密，密钥根据 6569736f6f636f6d 生成，生成方法见 genAESKey()
func TestAES(t *testing.T) {

	rawKey := anyrobotIngestAESKey

	aesKey := genAESKey(rawKey)
	var got = make([]byte, 16)
	for i := 0; i < len(got) && i < len(rawKey); i++ {
		got[i] = rawKey[i]
		if i+16 < len(rawKey) {
			got[i] ^= rawKey[i+16]
		}
	}
	t.Logf("AES 密钥: %s", base64.RawStdEncoding.EncodeToString(got))
	assert.Equal(t, aesKey, got)

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		t.Fatal(err)
	}
	_ = block

	for _, plain := range [][]byte{
		[]byte("kafkaclient"),
		[]byte("anyrobot"),
		[]byte("eisoo.com123"),
	} {
		_ = ar_crypto.NewAESCipher(string(anyrobotAESKey)).Encrypt(string(plain))
		base64edSecret := ar_cipters.EncryptPassword(string(plain))

		secret := blockEncrypt(block, plain)

		t.Logf("AES 加密\n明文: %s\n密文 base64: %s\n密文 base64: %s", plain, base64edSecret, base64.StdEncoding.EncodeToString(secret))
	}

	for _, base64edSecret := range []string{
		"pEe/1ToFSNVkbnEJ6RYnGw==",
		"0wyMl36ec8LNe2Cqv9oq+g==",
	} {
		plain := ar_cipters.DecryptPassword(base64edSecret)
		t.Logf("AES 解密\n密文 base64: %s\n明文: %s", base64edSecret, plain)
	}
}

func TestRSA(t *testing.T) {
	for _, r := range []string{
		"anyrobot",
		"eisoo.com123",
	} {
		s, err := cipters.RsaEncryptBase64(r)
		if err != nil {
			t.Error(err)
			continue
		}
		t.Logf("RSA 加密\n明文: %s\n密文: %s", r, s)
	}

	for _, s := range []string{
		"pEe/1ToFSNVkbnEJ6RYnGw==",
		"0wyMl36ec8LNe2Cqv9oq+g==",
	} {
		r, err := cipters.RsaDecryptBase64(s)
		if err != nil {
			t.Error(err)
			continue
		}
		t.Logf("RSA 解密\n密文: %s\n明文: %s", s, r)
	}
}
