package thunes_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/neatjson/neatjsons"
)

// TestClient_GetPayers verifies payer list retrieval
// Tests paginated available payers (banks and wallets) listing
//
// TestClient_GetPayers 验证支付方列表检索
// 测试分页可用支付方（银行和钱包）列表
func TestClient_GetPayers(t *testing.T) {
	result, exc := caseClient.GetPayers(context.Background(), 1, 50)
	require.Nil(t, exc)
	t.Log(neatjsons.S(result))
}
