package thunes_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/neatjson/neatjsons"
)

// TestClient_GetCountries verifies country list retrieval
// Tests paginated supported countries listing
//
// TestClient_GetCountries 验证国家列表检索
// 测试分页支持国家列表
func TestClient_GetCountries(t *testing.T) {
	result, exc := caseClient.GetCountries(context.Background(), 1, 50)
	require.Nil(t, exc)
	t.Log(neatjsons.S(result))

	require.NotEmpty(t, result.Rows)
}
