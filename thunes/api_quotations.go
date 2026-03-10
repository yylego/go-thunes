package thunes

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yylego/go-thunes/internal/endpoints"
	"github.com/shopspring/decimal"
	"github.com/yylego/must"
)

// QuotationModeEnum represents quotation calculation mode
// Determines whether quote is based on source (sending) or destination (receiving) amount
//
// QuotationModeEnum 表示报价计算模式
// 决定报价基于源（发送）金额还是目标（接收）金额
type QuotationModeEnum string

const (
	SourceAmount      QuotationModeEnum = "SOURCE_AMOUNT"      // Specify sending amount, calculate receiving // 指定发送金额，计算接收金额
	DestinationAmount QuotationModeEnum = "DESTINATION_AMOUNT" // Specify receiving amount, calculate sending // 指定接收金额，计算发送金额
)

// MustNewQuotationModeEnum creates QuotationModeEnum from string with validation
// Panics if value is not valid quotation mode
//
// MustNewQuotationModeEnum 从字符串创建 QuotationModeEnum 并验证
// 如果值不是有效的报价模式则panic
func MustNewQuotationModeEnum(value string) QuotationModeEnum {
	enum := QuotationModeEnum(value)
	must.In(enum, []QuotationModeEnum{SourceAmount, DestinationAmount})
	return enum
}

// TransactionTypeEnum represents transaction type between parties
// Defines whether transaction is between customers, businesses, or mixed
//
// TransactionTypeEnum 表示参与方之间的交易类型
// 定义交易是在客户、企业之间还是混合
type TransactionTypeEnum string

const (
	C2C TransactionTypeEnum = "C2C" // Customer to Customer // 客户到客户
	C2B TransactionTypeEnum = "C2B" // Customer to Business // 客户到企业
	B2C TransactionTypeEnum = "B2C" // Business to Customer // 企业到客户
	B2B TransactionTypeEnum = "B2B" // Business to Business // 企业到企业
)

// MustNewTransactionTypeEnum creates TransactionTypeEnum from string with validation
// Panics if value is not valid transaction type
//
// MustNewTransactionTypeEnum 从字符串创建 TransactionTypeEnum 并验证
// 如果值不是有效的交易类型则panic
func MustNewTransactionTypeEnum(value string) TransactionTypeEnum {
	enum := TransactionTypeEnum(value)
	must.In(enum, []TransactionTypeEnum{C2C, C2B, B2C, B2B})
	return enum
}

// CreateQuotationParam represents parameters for creating quotation
// Contains all required information to request money transfer quote
//
// CreateQuotationParam 表示创建报价的参数
// 包含请求汇款报价所需的所有信息
type CreateQuotationParam struct {
	ExternalID      string              `json:"external_id"`      // Client-side unique ID // 客户端唯一标识符
	PayerID         string              `json:"payer_id"`         // Payer ID (string format per API examples) // 支付方 ID（按 API 示例为字符串格式）
	Mode            QuotationModeEnum   `json:"mode"`             // Quotation calculation mode // 报价计算模式
	TransactionType TransactionTypeEnum `json:"transaction_type"` // Transaction type // 交易类型
	Source          *SourceInput        `json:"source"`           // Source amount and currency // 源金额和货币
	Destination     *DestinationInput   `json:"destination"`      // Destination amount and currency // 目标金额和货币
}

// QuotationObject represents quotation response from Thunes API
// Locks exchange rate and calculates fees for money transfer
// Quotation expires after specified time (typically 24 hours)
//
// QuotationObject 表示来自 Thunes API 的报价响应
// 锁定汇率并计算汇款手续费
// 报价在指定时间后过期（通常为 24 小时）
type QuotationObject struct {
	ID              int64              `json:"id"`                // Quotation unique ID // 报价唯一标识符
	ExternalID      string             `json:"external_id"`       // Client-side unique ID // 客户端唯一标识符
	Payer           *PayerObject       `json:"payer"`             // Destination payer details // 目标支付方详情
	Mode            string             `json:"mode"`              // Quotation mode (SOURCE_AMOUNT or DESTINATION_AMOUNT) // 报价模式
	TransactionType string             `json:"transaction_type"`  // Transaction type (C2C, B2C, etc.) // 交易类型
	Source          *SourceObject      `json:"source"`            // Sending amount and currency // 发送金额和货币
	Destination     *DestinationObject `json:"destination"`       // Receiving amount and currency // 接收金额和货币
	SentAmount      *SentAmountObject  `json:"sent_amount"`       // Actual deducted amount // 实际扣除金额
	WholesaleFxRate decimal.Decimal    `json:"wholesale_fx_rate"` // Locked wholesale exchange rate // 锁定的批发汇率
	Fee             *FeeObject         `json:"fee"`               // Transaction fee breakdown // 交易手续费明细
	CreationDate    string             `json:"creation_date"`     // When quotation was created // 报价创建时间
	ExpirationDate  string             `json:"expiration_date"`   // When quotation expires // 报价过期时间
}

// CreateQuotation creates new quotation for money transfer
// Locks exchange rate and calculates all fees before transaction
// Quotation must be used before expiration to maintain locked rate
//
// CreateQuotation 创建新的汇款报价
// 在交易前锁定汇率并计算所有费用
// 必须在过期前使用报价以保持锁定的汇率
func (c *Client) CreateQuotation(ctx context.Context, param *CreateQuotationParam) (*QuotationObject, *Exception) {
	const apiName = "THUNES-CREATE-QUOTATION"
	// THUNES DOC: https://docs.thunes.com/money-transfer/v2/#quotations
	uri := endpoints.Quotations

	result := &QuotationObject{}
	response, err := c.restyClient.R().SetContext(ctx).SetBody(param).SetResult(result).Post(uri)
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s] API", apiName))
	}
	if response.StatusCode() != http.StatusCreated {
		return nil, NewStatusException(apiName, response)
	}
	return result, nil
}

// GetQuotation retrieves existing quotation by external ID
// Returns quotation details including all calculated amounts and rates
//
// GetQuotation 通过外部 ID 获取现有报价
// 返回包括所有计算金额和汇率的报价详情
func (c *Client) GetQuotation(ctx context.Context, externalID string) (*QuotationObject, *Exception) {
	const apiName = "THUNES-GET-QUOTATION"
	// THUNES DOC: https://docs.thunes.com/money-transfer/v2/#quotations
	// 使用第二个接口 按照 ext 查询数据
	// GET /v2/money-transfer/quotations/ext-{external_id}
	uri := fmt.Sprintf(endpoints.GetQuotation, externalID)

	result := &QuotationObject{}
	response, err := c.restyClient.R().SetContext(ctx).SetResult(result).Get(uri)
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s] API", apiName))
	}
	if response.StatusCode() != http.StatusOK {
		return nil, NewStatusException(apiName, response)
	}
	return result, nil
}
