package test

import (
	"os"
	"testing"
)

// 读取环境变量，为空时测试用例立刻失败
func MustGetenv(t *testing.T, key string) string {
	t.Helper()

	val := os.Getenv(key)
	if val == "" {
		t.Fatalf("env %s is missing", key)
	}
	t.Logf("get env %s: %s", key, val)

	return val
}

// 读取环境变量，为空时跳过当前测试用例
func ShouldGetenv(t *testing.T, key string) string {
	t.Helper()

	val := os.Getenv(key)
	if val == "" {
		t.Skipf("env %s is missing", key)
	}
	t.Logf("get env %s: %s", key, val)

	return val
}
