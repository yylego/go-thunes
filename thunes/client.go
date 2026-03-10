// Package thunes: Thunes Money Transfer API client implementation
// Provides complete Go SDK for Thunes global money transfer platform
// Enables transfers across mobile wallets, bank accounts, cards, and cash pickup
// Supports quotations, transactions, balances, payers, and country operations
// Features automatic retry, authentication, and comprehensive error handling
//
// thunes: Thunes 汇款转账 API 客户端实现
// 为 Thunes 全球汇款平台提供完整的 Go SDK
// 支持通过移动钱包、银行账户、卡和现金提取进行转账
// 支持报价、交易、余额、支付方和国家操作
// 具有自动重试、身份验证和完善的错误处理功能
package thunes

import (
	"encoding/base64"
	"net/http"
	"time"

	restyv2 "github.com/go-resty/resty/v2"
	"github.com/yylego/must"
)

// Config represents Thunes API client configuration
// Contains essential authentication and connection parameters
//
// Config 表示 Thunes API 客户端配置
// 包含基本的身份验证和连接参数
type Config struct {
	BaseURL       string // Thunes API base URL // Thunes API 基础 URL
	RequestKey    string // API request key for authentication // API 请求密钥用于身份验证
	RequestSecret string // API request secret for authentication // API 请求密钥用于身份验证
}

// Client represents Thunes API client instance
// Wraps resty HTTP client with Thunes-specific configuration
//
// Client 表示 Thunes API 客户端实例
// 使用 Thunes 特定配置包装 resty HTTP 客户端
type Client struct {
	restyClient *restyv2.Client // HTTP client with retry and auth // 带重试和认证的 HTTP 客户端
}

// NewClient creates new Thunes API client instance
// Configures HTTP client with connection pooling, timeouts, and retry logic
// Sets up Basic authentication using provided credentials
//
// NewClient 创建新的 Thunes API 客户端实例
// 配置带有连接池、超时和重试逻辑的 HTTP 客户端
// 使用提供的凭据设置 Basic 身份验证
func NewClient(config *Config) *Client {
	restyClient := restyv2.NewWithClient(&http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        20, // from java: manager.setMaxTotal(20);
			MaxIdleConnsPerHost: 5,  // from java: manager.setDefaultMaxPerRoute(5);
			TLSHandshakeTimeout: 15 * time.Second,
		},
		Timeout: 60 * time.Second,
	})
	restyClient.SetBaseURL(must.Nice(config.BaseURL))
	restyClient.SetHeaders(map[string]string{
		"Authorization": makeAuthorization(config),
	})
	restyClient.SetRetryCount(2)
	restyClient.SetRetryWaitTime(5 * time.Second)
	restyClient.AddRetryCondition(func(response *restyv2.Response, err error) bool {
		return response.StatusCode() >= 500
	})

	return &Client{
		restyClient: restyClient,
	}
}

// makeAuthorization builds Basic authentication header value
// Encodes API key and secret in Base64 format
//
// makeAuthorization 构建 Basic 身份验证头值
// 将 API 密钥和密钥编码为 Base64 格式
func makeAuthorization(config *Config) string {
	authToken := must.Nice(config.RequestKey) + ":" + must.Nice(config.RequestSecret)
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(authToken))
}
