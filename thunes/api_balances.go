package thunes

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yylego/go-thunes/internal/endpoints"
	"github.com/shopspring/decimal"
	"github.com/yylego/must/mustnum"
)

// BalanceObject represents account balance information for single currency
// https://docs.thunes.com/money-transfer/v2/#balance
//
// BalanceObject 表示单个货币的账户余额信息
type BalanceObject struct {
	ID             int64           `json:"id"`              // Balance unique ID // 余额唯一标识符
	Currency       string          `json:"currency"`        // Currency code // 货币代码
	Balance        decimal.Decimal `json:"balance"`         // Current total balance // 当前总余额
	Pending        decimal.Decimal `json:"pending"`         // Pending amount in transit // 传输中金额（交易已确认，尚未完成或拒绝）
	Available      decimal.Decimal `json:"available"`       // Available for new transactions (balance - pending + credit) // 可用于新交易的余额
	CreditFacility decimal.Decimal `json:"credit_facility"` // Credit facility amount // 信贷额度
}

// GetBalances retrieves paginated list of account balances for all currencies
// Returns balance information including available, pending, and credit amounts
//
// GetBalances 获取所有货币的账户余额分页列表
// 返回包括可用、待处理和信贷金额的余额信息
func (c *Client) GetBalances(ctx context.Context, pageNum int, pageSize int) (*PagingResult[*BalanceObject], *Exception) {
	mustnum.Positive(pageNum) // THUNES服务接收的页码只能从1开始
	mustnum.Positive(pageSize)

	const apiName = "THUNES-GET-BALANCES"
	// THUNES DOC: https://docs.thunes.com/money-transfer/v2/#balances
	uri := fmt.Sprintf(endpoints.Balances, pageNum, pageSize)

	var rows []*BalanceObject
	response, err := c.restyClient.R().SetContext(ctx).SetResult(&rows).Get(uri)
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s] API", apiName))
	}
	if response.StatusCode() != http.StatusOK {
		return nil, NewStatusException(apiName, response)
	}
	return parsePagingResponse(response, rows, apiName)
}
