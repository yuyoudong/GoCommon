package test

import (
	"os"
	"strconv"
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

func MustGetIntFromEnv(t *testing.T, key string) int {
	t.Helper()

	val := os.Getenv(key)
	if val == "" {
		t.Fatalf("env %s is missing", key)
	}

	v, err := strconv.Atoi(val)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("get int from env %s: %d", key, v)

	return v
}

func ShouldGetIntFromEnv(t *testing.T, key string) int {
	t.Helper()

	val := os.Getenv(key)
	if val == "" {
		t.Skipf("env %s is missing", key)
	}

	v, err := strconv.Atoi(val)
	if err != nil {
		t.Skip(err)
	}
	t.Logf("get int from env %s: %d", key, v)

	return v
}
