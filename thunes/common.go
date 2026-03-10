package thunes

import (
	"github.com/shopspring/decimal"
)

// SourceObject represents source amount and currency information in response
// https://docs.thunes.com/money-transfer/v2/#source
//
// SourceObject 表示响应中的源金额和货币信息
type SourceObject struct {
	Amount         decimal.Decimal `json:"amount"`           // API 支持 string 和 number 类型
	Currency       string          `json:"currency"`         // Source currency code // 源货币代码
	CountryIsoCode string          `json:"country_iso_code"` // Source country ISO code // 源国家 ISO 代码
}

// SourceInput represents source parameters for quotation creation
// https://docs.thunes.com/money-transfer/v2/#source
//
// SourceInput 表示创建报价的源参数
type SourceInput struct {
	CountryIsoCode string `json:"country_iso_code"` // Source country ISO code // 源国家 ISO 代码
	Currency       string `json:"currency"`         // Source currency code // 源货币代码
	Amount         string `json:"amount"`           // 使用 string 类型，传 0 或 "0" 无效，需传空字符串 "" 表示不指定金额
}

// DestinationObject represents destination amount and currency in response
// https://docs.thunes.com/money-transfer/v2/#destination
//
// DestinationObject 表示响应中的目标金额和货币
type DestinationObject struct {
	Amount   decimal.Decimal `json:"amount"`   // API 支持 string 和 number 类型
	Currency string          `json:"currency"` // Destination currency code // 目标货币代码
}

// DestinationInput represents destination parameters for quotation creation
// https://docs.thunes.com/money-transfer/v2/#destination
//
// DestinationInput 表示创建报价的目标参数
type DestinationInput struct {
	Amount   string `json:"amount"`   // 使用 string 类型，传 0 或 "0" 无效，需传空字符串 "" 表示不指定金额
	Currency string `json:"currency"` // Destination currency code // 目标货币代码
}

// ServiceObject represents transfer service information
// https://docs.thunes.com/money-transfer/v2/#service
//
// ServiceObject 表示转账服务信息
type ServiceObject struct {
	ID   int32  `json:"id"`   // Service unique ID // 服务唯一标识符
	Name string `json:"name"` // Service display name // 服务显示名称
}

// SentAmountObject represents actual sent amount with currency
// https://docs.thunes.com/money-transfer/v2/#sent-amount
//
// SentAmountObject 表示实际发送金额和货币
type SentAmountObject struct {
	Currency string          `json:"currency"` // Sent amount currency // 发送金额货币
	Amount   decimal.Decimal `json:"amount"`   // Sent amount value // 发送金额数值
}

// FeeObject represents transaction fee information
// https://docs.thunes.com/money-transfer/v2/#fee
//
// FeeObject 表示交易手续费信息
type FeeObject struct {
	Currency string          `json:"currency"` // Fee currency code // 手续费货币代码
	Amount   decimal.Decimal `json:"amount"`   // Fee amount value // 手续费金额数值
}

// RateObject represents exchange rate range information
// https://docs.thunes.com/money-transfer/v2/#rate
//
// RateObject 表示汇率范围信息
type RateObject struct {
	SourceAmountMin decimal.Decimal `json:"source_amount_min"` // Minimum source amount // 最小源金额
	SourceAmountMax decimal.Decimal `json:"source_amount_max"` // Maximum source amount // 最大源金额
	WholesaleFxRate decimal.Decimal `json:"wholesale_fx_rate"` // Wholesale exchange rate // 批发汇率
}

// TransactionTypesObject represents available transaction types
// https://docs.thunes.com/money-transfer/v2/#transaction-type-information-list
//
// TransactionTypesObject 表示可用的交易类型
type TransactionTypesObject struct {
	C2C map[string]any `json:"C2C"` // Customer to Customer // 客户到客户
	C2B map[string]any `json:"C2B"` // Customer to Business // 客户到企业
	B2C map[string]any `json:"B2C"` // Business to Customer // 企业到客户
	B2B map[string]any `json:"B2B"` // Business to Business // 企业到企业
}

// Deprecated: TransactionTypeObject 暂未实现，保留用于未来扩展
type TransactionTypeObject struct { // https://docs.thunes.com/money-transfer/v2/#transaction-type-information

}

// Deprecated: CreditPartyIdentifierObject 暂未实现，保留用于未来扩展
type CreditPartyIdentifierObject struct { // https://docs.thunes.com/money-transfer/v2/#credit-party-identifier

}

// Deprecated: SenderObject 暂未完善，部分字段待补充
type SenderObject struct { // https://docs.thunes.com/money-transfer/v2/#sender
	Lastname                  string `json:"lastname"`
	Lastname2                 string `json:"lastname2"`
	Middlename                string `json:"middlename"`
	Firstname                 string `json:"firstname"`
	Nativename                string `json:"nativename"`
	NationalityCountryIsoCode string `json:"nationality_country_iso_code"`
	Code                      string `json:"code"`
	DateOfBirth               string `json:"date_of_birth"`
	CountryOfBirthIsoCode     string `json:"country_of_birth_iso_code"`
	Gender                    string `json:"gender"`
	Address                   string `json:"address"`
	PostalCode                string `json:"postal_code"`
	City                      string `json:"city"`
	CountryIsoCode            string `json:"country_iso_code"`
	Msisdn                    string `json:"msisdn"`
	Email                     string `json:"email"`
	IDType                    string `json:"id_type"`
	IDCountryIsoCode          string `json:"id_country_iso_code"`
	IDNumber                  string `json:"id_number"`
	IDDeliveryDate            string `json:"id_delivery_date"`
	IDExpirationDate          string `json:"id_expiration_date"`
	Occupation                string `json:"occupation"`
	ProvinceState             string `json:"province_state"`
	BeneficiaryRelationship   string `json:"beneficiary_relationship"`
	SourceOfFunds             string `json:"source_of_funds"`
	BankAccountNumber         string `json:"bank_account_number"`
}

// Deprecated: SendingBusinessObject 暂未实现，保留用于未来扩展
type SendingBusinessObject struct { // https://docs.thunes.com/money-transfer/v2/#sending-business

}

// Deprecated: BeneficiaryObject 暂未完善，部分字段待补充
type BeneficiaryObject struct { // https://docs.thunes.com/money-transfer/v2/#beneficiary
	Lastname                  string `json:"lastname"`
	Lastname2                 string `json:"lastname2"`
	Middlename                string `json:"middlename"`
	Firstname                 string `json:"firstname"`
	Nativename                string `json:"nativename"`
	NationalityCountryIsoCode string `json:"nationality_country_iso_code"`
	Code                      string `json:"code"`
	DateOfBirth               string `json:"date_of_birth"`
	CountryOfBirthIsoCode     string `json:"country_of_birth_iso_code"`
	Gender                    string `json:"gender"`
	Address                   string `json:"address"`
	PostalCode                string `json:"postal_code"`
	City                      string `json:"city"`
	CountryIsoCode            string `json:"country_iso_code"`
	Msisdn                    string `json:"msisdn"`
	Email                     string `json:"email"`
	IDType                    string `json:"id_type"`
	IDCountryIsoCode          string `json:"id_country_iso_code"`
	IDNumber                  string `json:"id_number"`
	IDDeliveryDate            string `json:"id_delivery_date"`
	IDExpirationDate          string `json:"id_expiration_date"`
	Occupation                string `json:"occupation"`
	BankAccountHolderName     string `json:"bank_account_holder_name"`
	ProvinceState             string `json:"province_state"`
}
