package thunes

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yylego/go-thunes/internal/endpoints"
	"github.com/shopspring/decimal"
	"github.com/yylego/must/mustnum"
)

// PayerObject represents payer (bank/wallet provider) information
// Payer is the destination where funds are credited (mobile wallet, bank, etc.)
// https://docs.thunes.com/money-transfer/v2/#payer
//
// PayerObject 表示支付方（银行/钱包提供商）信息
// 支付方是资金到账的目标（移动钱包、银行等）
type PayerObject struct {
	ID               int32                   `json:"id"`                // Payer unique ID // 支付方唯一标识符
	Name             string                  `json:"name"`              // Payer name // 支付方名称
	Precision        int32                   `json:"precision"`         // Decimal precision // 小数精度
	Increment        decimal.Decimal         `json:"increment"`         // Minimum amount increment // 最小金额增量
	Currency         string                  `json:"currency"`          // Payer currency // 支付方货币
	CountryIsoCode   string                  `json:"country_iso_code"`  // Country ISO code // 国家 ISO 代码
	Service          *ServiceObject          `json:"service"`           // Service information // 服务信息
	TransactionTypes *TransactionTypesObject `json:"transaction_types"` // Supported transaction types // 支持的交易类型
}

// GetPayers retrieves paginated list of available payers (banks and wallets)
// Returns payer information including supported currencies and transaction types
//
// GetPayers 获取可用支付方（银行和钱包）的分页列表
// 返回包括支持的货币和交易类型的支付方信息
func (c *Client) GetPayers(ctx context.Context, pageNum int, pageSize int) (*PagingResult[*PayerObject], *Exception) {
	mustnum.Positive(pageNum)  //这个接口不支持传0，页码只能从第1页开始
	mustnum.Positive(pageSize) //这里传0是没有意义的

	const apiName = "THUNES-GET-PAYERS"
	// THUNES DOC: https://docs.thunes.com/money-transfer/v2/#payers
	uri := fmt.Sprintf(endpoints.Payers, pageNum, pageSize)

	var rows []*PayerObject
	response, err := c.restyClient.R().SetContext(ctx).SetResult(&rows).Get(uri)
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s] API", apiName))
	}
	if response.StatusCode() != http.StatusOK {
		return nil, NewStatusException(apiName, response)
	}
	return parsePagingResponse(response, rows, apiName)
}
