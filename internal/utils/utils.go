package utils

import (
	"encoding/hex"
	"strconv"

	"github.com/google/uuid"
)

// FormatN converts int32 to decimal string representation
// Returns base-10 string format of the number
//
// FormatN 将 int32 转换为十进制字符串表示
// 返回数字的十进制字符串格式
func FormatN(v int32) string {
	return strconv.FormatInt(int64(v), 10)
}

// NewUUID generates new UUID and returns as hex string
// Returns lowercase hex-encoded UUID without dashes
//
// NewUUID 生成新的 UUID 并以十六进制字符串返回
// 返回不带短横线的小写十六进制编码 UUID
func NewUUID() string {
	u := uuid.New()
	return hex.EncodeToString(u[:])
}
