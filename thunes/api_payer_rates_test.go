package thunes_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/neatjson/neatjsons"
)

// TestClient_GetPayerRates verifies payer exchange rates retrieval
// Tests rates organized by transaction type and source currency
//
// TestClient_GetPayerRates 验证支付方汇率检索
// 测试按交易类型和源货币组织的汇率
func TestClient_GetPayerRates(t *testing.T) {
	result, exc := caseClient.GetPayerRates(context.Background(), int32(3460))
	require.Nil(t, exc)
	t.Log(neatjsons.S(result))

	require.Equal(t, "CNY", result.DestinationCurrency)
	map1, ok := result.Rates["C2C"]
	require.True(t, ok)
	rateObjects, ok := map1["USD"]
	require.True(t, ok)
	require.NotEmpty(t, rateObjects)

	t.Log(neatjsons.S(rateObjects))
}
