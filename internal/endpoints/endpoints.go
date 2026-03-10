// Package endpoints: Thunes API endpoint URL constants
// Contains all API endpoint paths for Thunes Money Transfer API v2
// Provides centralized URL management for consistent API access
//
// endpoints: Thunes API 端点 URL 常量
// 包含 Thunes 汇款转账 API v2 的所有端点路径
// 提供集中的 URL 管理以实现一致的 API 访问
package endpoints

// BasePath is the base path for all Thunes Money Transfer API v2 endpoints
// BasePath 是所有 Thunes 汇款转账 API v2 端点的基础路径
const BasePath = "/v2/money-transfer"

// Ping is health check endpoint
// Ping 是健康检查端点
const Ping = "/ping"

// Payers is endpoint for paginated payer list (banks/wallets)
// Payers 是分页支付方列表端点（银行/钱包）
const Payers = BasePath + "/payers?page=%d&per_page=%d"

// Balances is endpoint for paginated account balances by currency
// Balances 是按货币分页的账户余额端点
const Balances = BasePath + "/balances?page=%d&per_page=%d"

// Quotations is endpoint for creating quotations
// Quotations 是创建报价的端点
const Quotations = BasePath + "/quotations"

// GetQuotation is endpoint for retrieving quotation by external ID
// GetQuotation 是通过外部 ID 获取报价的端点
const GetQuotation = BasePath + "/quotations/ext-%s"

// CreateTransactions is endpoint for creating transactions from quotation
// CreateTransactions 是从报价创建交易的端点
const CreateTransactions = BasePath + "/quotations/ext-%s/transactions"

// ConfirmTransactions is endpoint for confirming transactions
// ConfirmTransactions 是确认交易的端点
const ConfirmTransactions = BasePath + "/transactions/ext-%s/confirm"

// GetTransaction is endpoint for retrieving transaction by external ID
// GetTransaction 是通过外部 ID 获取交易的端点
const GetTransaction = BasePath + "/transactions/ext-%s"

// Countries is endpoint for paginated country list
// Countries 是分页国家列表端点
const Countries = BasePath + "/countries?page=%d&per_page=%d"

// PayersRates is endpoint for payer exchange rates
// PayersRates 是支付方汇率端点
const PayersRates = BasePath + "/payers/%s/rates"

// Reports is endpoint for transaction reports
// Reports 是交易报告端点
const Reports = BasePath + "/reports?page=%d&per_page=%d"

// Movements is endpoint for balance movements
// Movements 是余额变动端点
const Movements = BasePath + "/balances/%s/movements?from_date=%s&to_date=%s"

// Files is endpoint for report files
// Files 是报告文件端点
const Files = BasePath + "/reports/%s/files/%s"

// CreditPartyInformation is endpoint for credit party information
// CreditPartyInformation 是收款方信息端点
const CreditPartyInformation = BasePath + "/payers/%d/%s/credit-party-information"

// CreditPartyVerification is endpoint for credit party verification
// CreditPartyVerification 是收款方验证端点
const CreditPartyVerification = BasePath + "/payers/%d/%s/credit-party-verification"
