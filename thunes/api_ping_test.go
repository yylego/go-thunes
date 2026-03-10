package thunes_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/neatjson/neatjsons"
)

// TestClient_GetPing verifies health check endpoint
// Ensures API service is available and responding correctly
//
// TestClient_GetPing 验证健康检查端点
// 确保 API 服务可用并正确响应
func TestClient_GetPing(t *testing.T) {
	result, exc := caseClient.GetPing(context.Background())
	require.Nil(t, exc)
	require.NotNil(t, result)

	t.Log(neatjsons.S(result))
}
