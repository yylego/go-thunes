package thunes_test

import (
	"context"
	"testing"

	"github.com/yylego/go-thunes/internal/utils"
	"github.com/yylego/go-thunes/thunes"
	"github.com/stretchr/testify/require"
	"github.com/yylego/must"
	"github.com/yylego/neatjson/neatjsons"
)

// TestClient_CreateQuotation verifies quotation creation
// Tests creating new quotation and validates response data
//
// TestClient_CreateQuotation 验证报价创建
// 测试创建新报价并验证响应数据
func TestClient_CreateQuotation(t *testing.T) {
	externalID := utils.NewUUID()
	quotation := caseCreateQuotation(t, externalID)
	t.Log(neatjsons.S(quotation))
	require.Equal(t, externalID, quotation.ExternalID)
	must.Same(3460, quotation.Payer.ID)
	require.Equal(t, "C2C", quotation.TransactionType)
}

// caseCreateQuotation creates quotation for test cases
// Helper function used by multiple tests
//
// caseCreateQuotation 为测试用例创建报价
// 被多个测试使用的辅助函数
func caseCreateQuotation(t *testing.T, externalID string) *thunes.QuotationObject {
	quotation, exc := caseClient.CreateQuotation(context.Background(), &thunes.CreateQuotationParam{
		ExternalID:      externalID,
		PayerID:         "3460",
		Mode:            "DESTINATION_AMOUNT",
		TransactionType: "C2C",
		Source: &thunes.SourceInput{
			CountryIsoCode: "KHM",
			Currency:       "USD",
			Amount:         "", // 因为你选的是 DESTINATION_AMOUNT，这里就不要填任何东西，否则就会报错
		},
		Destination: &thunes.DestinationInput{
			Amount:   "100",
			Currency: "CNY",
		},
	})
	require.Nil(t, exc)
	return quotation
}

// TestClient_GetQuotation verifies quotation retrieval
// Tests retrieving existing quotation by external ID
//
// TestClient_GetQuotation 验证报价检索
// 测试通过外部 ID 检索现有报价
func TestClient_GetQuotation(t *testing.T) {
	externalID := utils.NewUUID()
	{
		quotation := caseCreateQuotation(t, externalID)
		require.Equal(t, quotation.ExternalID, externalID)
	}
	quotation, exc := caseClient.GetQuotation(context.Background(), externalID)
	require.Nil(t, exc)
	t.Log(neatjsons.S(quotation))
	require.Equal(t, externalID, quotation.ExternalID)
	must.Same(3460, quotation.Payer.ID)
	require.Equal(t, "C2C", quotation.TransactionType)
}
