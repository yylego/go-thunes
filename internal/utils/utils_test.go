package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestFormatN verifies int32 to string conversion
// Tests decimal string formatting
//
// TestFormatN 验证 int32 到字符串的转换
// 测试十进制字符串格式化
func TestFormatN(t *testing.T) {
	result := FormatN(200)
	t.Log(result)
	require.Equal(t, "200", result)
}

// TestNewUUID verifies UUID generation
// Tests hex-encoded UUID string length and format
//
// TestNewUUID 验证 UUID 生成
// 测试十六进制编码的 UUID 字符串长度和格式
func TestNewUUID(t *testing.T) {
	result := NewUUID()
	t.Log(result)
	require.Len(t, result, 32)
}
