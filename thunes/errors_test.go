package thunes_test

import (
	"testing"

	"github.com/yylego/go-thunes/thunes"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"github.com/yylego/neatjson/neatjsons"
)

// TestNewThunesError verifies exception creation
// Tests basic exception initialization with cause and message
//
// TestNewThunesError 验证异常创建
// 测试带原因和消息的基本异常初始化
func TestNewThunesError(t *testing.T) {
	exc := thunes.NewThunesException(errors.New("wrong"), "warning")
	require.Equal(t, "warning", exc.Message)

	t.Log(neatjsons.S(exc))
}

// TestMetadata_GetStatusCode verifies metadata status code handling
// Tests default status code value and getter
//
// TestMetadata_GetStatusCode 验证元数据状态码处理
// 测试默认状态码值和获取器
func TestMetadata_GetStatusCode(t *testing.T) {
	exc := thunes.NewThunesException(errors.New("wrong"), "warning")
	require.Equal(t, 0, exc.Metadata.GetStatusCode())

	t.Log(neatjsons.S(exc))
}

// TestMetadata_GetResponseContent verifies metadata response content handling
// Tests setting and getting response content from metadata
//
// TestMetadata_GetResponseContent 验证元数据响应内容处理
// 测试从元数据设置和获取响应内容
func TestMetadata_GetResponseContent(t *testing.T) {
	exc := thunes.NewThunesException(errors.New("wrong"), "warning")
	require.Equal(t, 0, exc.Metadata.GetStatusCode())

	exc.Metadata.SetResponseContent("content-message")
	require.Equal(t, "content-message", exc.Metadata.GetResponseContent())

	t.Log(neatjsons.S(exc))
}
