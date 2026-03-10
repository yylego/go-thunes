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

// TestClient_CreateTransaction verifies transaction creation
// Disabled by default (if false) to prevent actual money transfers in tests
//
// TestClient_CreateTransaction 验证交易创建
// 默认禁用（if false）以防止测试中的实际转账
func TestClient_CreateTransaction(t *testing.T) {
	if false {
		externalID := utils.NewUUID()
		quotation := caseCreateQuotation(t, externalID)
		require.Equal(t, quotation.ExternalID, externalID)

		require.Equal(t, externalID, quotation.ExternalID)
		must.Same(3460, quotation.Payer.ID)
		require.Equal(t, "C2C", quotation.TransactionType)

		transactionObject, exc := caseClient.CreateTransaction(context.Background(), quotation.ExternalID, &thunes.CreateTransactionParam{
			ExternalID:            quotation.ExternalID, // OK // But you can also use a random string
			CreditPartyIdentifier: map[string]string{
				// see https://docs.thunes.com/money-transfer/v2/#credit-party-identifier
			},
			Beneficiary: map[string]string{
				// see https://docs.thunes.com/money-transfer/v2/#beneficiary
			},
			ReceivingBusiness: nil, // Keep none when the transaction type is C2C
			Sender:            map[string]string{
				// see https://docs.thunes.com/money-transfer/v2/#sender
			},
			SendingBusiness:     nil,                 // Keep none when the transaction type is C2C
			PurposeOfRemittance: "PERSONAL_TRANSFER", // see https://docs.thunes.com/money-transfer/v2/#purpose-of-remittance
			CallbackUrl:         "",                  // set a callback address which can receive the thunes callback request
		})
		require.Nil(t, exc)
		t.Log(neatjsons.S(transactionObject))
	}
}

// TestClient_ConfirmTransaction verifies transaction confirmation
// Disabled by default (if false) to prevent actual money transfers in tests
//
// TestClient_ConfirmTransaction 验证交易确认
// 默认禁用（if false）以防止测试中的实际转账
func TestClient_ConfirmTransaction(t *testing.T) {
	if false {
		externalID := utils.NewUUID() // fake value
		transactionObject, exc := caseClient.ConfirmTransaction(context.Background(), externalID)
		require.Nil(t, exc)
		t.Log(neatjsons.S(transactionObject))
	}
}

// TestClient_GetTransaction verifies transaction retrieval
// Disabled by default (if false) as it requires valid transaction ID
//
// TestClient_GetTransaction 验证交易检索
// 默认禁用（if false）因为需要有效的交易 ID
func TestClient_GetTransaction(t *testing.T) {
	if false {
		externalID := utils.NewUUID() // fake value
		transactionObject, exc := caseClient.GetTransaction(context.Background(), externalID)
		require.Nil(t, exc)
		t.Log(neatjsons.S(transactionObject))
	}
}
