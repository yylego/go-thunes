package thunes

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yylego/go-thunes/internal/endpoints"
	"github.com/yylego/go-thunes/internal/utils"
)

// PayerRates represents exchange rates for specific payer
// Contains rates organized by transaction type and source currency
//
// PayerRates 表示特定支付方的汇率
// 包含按交易类型和源货币组织的汇率
type PayerRates struct {
	DestinationCurrency string                              `json:"destination_currency"` // Destination currency code // 目标货币代码
	Rates               map[string]map[string][]*RateObject `json:"rates"`                // Rates by transaction type and source currency // 按交易类型和源货币的汇率
}

// GetPayerRates retrieves exchange rates for specific payer
// Returns rates organized by transaction type and source currency
//
// GetPayerRates 获取特定支付方的汇率
// 返回按交易类型和源货币组织的汇率
func (c *Client) GetPayerRates(ctx context.Context, payerID int32) (*PayerRates, *Exception) {
	const apiName = "THUNES-GET-PAYER-CURRENCY-RATES"
	// THUNES DOC: https://docs.thunes.com/money-transfer/v2/#payer-rates
	uri := fmt.Sprintf(endpoints.PayersRates, utils.FormatN(payerID))

	result := &PayerRates{}
	response, err := c.restyClient.R().SetContext(ctx).SetResult(result).Get(uri)
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s] API", apiName))
	}
	if response.StatusCode() != http.StatusOK {
		return nil, NewStatusException(apiName, response)
	}
	return result, nil
}
