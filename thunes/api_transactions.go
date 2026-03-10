package thunes

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yylego/go-thunes/internal/endpoints"
	"github.com/shopspring/decimal"
	"github.com/yylego/must"
)

// CreateTransactionParam represents parameters for creating transaction
// Contains beneficiary, sender information and transaction details
//
// CreateTransactionParam 表示创建交易的参数
// 包含受益人、发件人信息和交易详情
type CreateTransactionParam struct {
	ExternalID            string            `json:"external_id"`             // Client-side unique ID // 客户端唯一标识符
	CreditPartyIdentifier map[string]string `json:"credit_party_identifier"` // Recipient account (phone/bank number) // 收款账户（手机号/银行账号）
	Beneficiary           map[string]string `json:"beneficiary"`             // Beneficiary identity information // 受益人身份信息
	ReceivingBusiness     map[string]string `json:"receiving_business"`      // Receiving business (for C2B/B2B) // 收款机构（用于 C2B/B2B）
	Sender                map[string]string `json:"sender"`                  // Sender identity information // 发件人身份信息
	SendingBusiness       map[string]string `json:"sending_business"`        // Sending business (for B2C/B2B) // 发款机构（用于 B2C/B2B）
	PurposeOfRemittance   string            `json:"purpose_of_remittance"`   // Purpose of remittance // 汇款目的
	CallbackUrl           string            `json:"callback_url"`            // Callback URL for status updates // 状态更新回调 URL
}

// TransactionObject represents transaction response from Thunes API
// Contains complete transaction details including status and amounts
//
// TransactionObject 表示来自 Thunes API 的交易响应
// 包含完整的交易详情，包括状态和金额
type TransactionObject struct {
	ID                        int64              `json:"id"`                          // Transaction unique ID // 交易唯一标识符
	Status                    string             `json:"status"`                      // Transaction status // 交易状态
	StatusMessage             string             `json:"status_message"`              // Status message // 状态消息
	StatusClass               string             `json:"status_class"`                // Status class code // 状态类别代码
	StatusClassMessage        string             `json:"status_class_message"`        // Status class message // 状态类别消息
	ExternalID                string             `json:"external_id"`                 // Client-side unique ID // 客户端唯一标识符
	ExternalCode              string             `json:"external_code"`               // External code // 外部代码
	TransactionType           string             `json:"transaction_type"`            // Transaction type // 交易类型
	PayerTransactionReference string             `json:"payer_transaction_reference"` // Payer transaction reference // 支付方交易参考号
	PayerTransactionCode      string             `json:"payer_transaction_code"`      // Payer transaction code // 支付方交易代码
	CreationDate              string             `json:"creation_date"`               // Transaction creation timestamp // 交易创建时间戳
	ExpirationDate            string             `json:"expiration_date"`             // Transaction expiration timestamp // 交易过期时间戳
	CreditPartyIdentifier     map[string]any     `json:"credit_party_identifier"`     // Credit party ID // 收款方标识符
	Source                    *SourceObject      `json:"source"`                      // Source amount and currency // 源金额和货币
	Destination               *DestinationObject `json:"destination"`                 // Destination amount and currency // 目标金额和货币
	Payer                     *PayerObject       `json:"payer"`                       // Payer information // 支付方信息
	Sender                    map[string]any     `json:"sender"`                      // Sender information // 发件人信息
	Beneficiary               map[string]any     `json:"beneficiary"`                 // Beneficiary information // 受益人信息
	SendingBusiness           map[string]any     `json:"sending_business"`            // Sending business information // 发款机构信息
	ReceivingBusiness         map[string]any     `json:"receiving_business"`          // Receiving business information // 收款机构信息
	CallbackUrl               string             `json:"callback_url"`                // Callback URL // 回调 URL
	SentAmount                *SentAmountObject  `json:"sent_amount"`                 // Sent amount // 发送金额
	WholesaleFxRate           decimal.Decimal    `json:"wholesale_fx_rate"`           // Wholesale exchange rate // 批发汇率
	RetailRate                decimal.Decimal    `json:"retail_rate"`                 // Retail exchange rate // 零售汇率
	RetailFee                 decimal.Decimal    `json:"retail_fee"`                  // Retail fee // 零售手续费
	RetailFeeCurrency         string             `json:"retail_fee_currency"`         // Retail fee currency // 零售手续费货币
	Fee                       *FeeObject         `json:"fee"`                         // Transaction fee // 交易手续费
	PurposeOfRemittance       string             `json:"purpose_of_remittance"`       // Purpose of remittance // 汇款目的
	DocumentReferenceNumber   string             `json:"document_reference_number"`   // Document reference number // 文档参考号
	AdditionalInformation1    string             `json:"additional_information_1"`    // Additional information field 1 // 附加信息字段 1
	AdditionalInformation2    string             `json:"additional_information_2"`    // Additional information field 2 // 附加信息字段 2
	AdditionalInformation3    string             `json:"additional_information_3"`    // Additional information field 3 // 附加信息字段 3
	Reference                 string             `json:"reference"`                   // Transaction reference // 交易参考号
}

// CreateTransaction creates new transaction based on quotation
// Submits transaction details but does NOT process transfer yet
// Must call ConfirmTransaction to initiate actual money movement
// Note: quotation external ID can match transaction external ID
//
// CreateTransaction 基于报价创建新交易
// 提交交易详情但尚未处理转账
// 必须调用 ConfirmTransaction 才能启动实际的资金转移
// 注意：报价外部 ID 可以与交易外部 ID 相同
func (c *Client) CreateTransaction(ctx context.Context, quotationExternalID string, param *CreateTransactionParam) (*TransactionObject, *Exception) {
	must.Nice(quotationExternalID)
	must.Full(param)
	must.Nice(param.ExternalID)

	const apiName = "THUNES-CREATE-TRANSACTION-ORDER"
	// THUNES DOC: https://docs.thunes.com/money-transfer/v2/#transactions
	// 使用第二个接口 通过 ext 创建交易单
	// POST /v2/money-transfer/quotations/ext-{external_id}/transactions
	uri := fmt.Sprintf(endpoints.CreateTransactions, quotationExternalID)

	result := &TransactionObject{}
	response, err := c.restyClient.R().SetContext(ctx).SetBody(param).SetResult(result).Post(uri)
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s] API", apiName))
	}
	if response.StatusCode() != http.StatusCreated {
		return nil, NewStatusException(apiName, response)
	}
	return result, nil
}

// ConfirmTransaction confirms created transaction to proceed with transfer
// Moves funds from available to pending balance and initiates processing
// Must be called after CreateTransaction to execute actual money movement
//
// ConfirmTransaction 确认已创建的交易以进行转账
// 将资金从可用余额移至待处理余额并启动处理
// 必须在 CreateTransaction 后调用以执行实际的资金转移
func (c *Client) ConfirmTransaction(ctx context.Context, externalID string) (*TransactionObject, *Exception) {
	const apiName = "THUNES-CONFIRM-TRANSACTION-ORDER"
	// THUNES DOC: https://docs.thunes.com/money-transfer/v2/#transactions
	// 使用第二个接口 通过 ext 确认交易单
	// POST /v2/money-transfer/transactions/ext-{external_id}/confirm
	uri := fmt.Sprintf(endpoints.ConfirmTransactions, externalID)

	result := &TransactionObject{}
	response, err := c.restyClient.R().SetContext(ctx).SetBody(map[string]any{}).SetResult(result).Post(uri)
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s] API", apiName))
	}
	if response.StatusCode() != http.StatusOK {
		return nil, NewStatusException(apiName, response)
	}
	return result, nil
}

// GetTransaction retrieves existing transaction by external ID
// Returns current transaction status and all transaction details
//
// GetTransaction 通过外部 ID 获取现有交易
// 返回当前交易状态和所有交易详情
func (c *Client) GetTransaction(ctx context.Context, externalID string) (*TransactionObject, *Exception) {
	const apiName = "THUNES-GET-TRANSACTION-ORDER"
	// THUNES DOC: https://docs.thunes.com/money-transfer/v2/#transactions
	// 使用第二个接口 通过 ext 查询交易单
	// GET /v2/money-transfer/transactions/ext-{external_id}
	uri := fmt.Sprintf(endpoints.GetTransaction, externalID)

	result := &TransactionObject{}
	response, err := c.restyClient.R().SetContext(ctx).SetResult(result).Get(uri)
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s] API", apiName))
	}
	if response.StatusCode() != http.StatusOK {
		return nil, NewStatusException(apiName, response)
	}
	return result, nil
}
