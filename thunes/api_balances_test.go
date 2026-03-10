package thunes_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/neatjson/neatjsons"
)

// TestClient_GetBalances verifies balance retrieval
// Tests paginated account balance listing for all currencies
//
// TestClient_GetBalances 验证余额检索
// 测试所有货币的分页账户余额列表
func TestClient_GetBalances(t *testing.T) {
	result, exc := caseClient.GetBalances(context.Background(), 1, 50)
	require.Nil(t, exc)
	t.Log(neatjsons.S(result))

	require.NotEmpty(t, result.Rows)
}
