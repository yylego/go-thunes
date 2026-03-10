package thunes

import (
	"fmt"
	"strconv"

	restyv2 "github.com/go-resty/resty/v2"
	"github.com/pkg/errors"
	"github.com/yylego/rese"
)

// Exception represents Thunes API operation exception
// Contains detailed context including status codes and response content
// Provides structured error information for better debugging
//
// Exception 表示 Thunes API 操作异常
// 包含详细上下文，包括状态码和响应内容
// 提供结构化错误信息以便更好地调试
type Exception struct {
	Reason   string   // Exception reason code // 异常原因代码
	Message  string   // Human-readable error message // 可读的错误消息
	Metadata Metadata // Additional context information // 附加上下文信息
	Cause    error    // Underlying error cause // 底层错误原因
}

// NewThunesException creates new Thunes API exception from error and message
// Initializes exception with default reason code and empty metadata
//
// NewThunesException 从错误和消息创建新的 Thunes API 异常
// 使用默认原因代码和空元数据初始化异常
func NewThunesException(cause error, message string) *Exception {
	exc := &Exception{
		Reason:   "THUNES_REQUEST_ERROR",
		Message:  message,
		Metadata: map[string]string{}, // 需要初始化 Metadata 确保它不为空引用
		Cause:    cause,
	}
	exc.Metadata.SetStatusCode(0) // 默认状态码为0
	return exc
}

// NewStatusException creates exception from HTTP response with wrong status
// Extracts status code, status text, and response content for context
//
// NewStatusException 从错误状态的 HTTP 响应创建异常
// 提取状态码、状态文本和响应内容作为上下文
func NewStatusException(apiName string, response *restyv2.Response) *Exception {
	message := fmt.Sprintf("wrong when calling [%s]: unexpected status code [%d] - status [%s]", apiName, response.StatusCode(), response.Status())
	exc := NewThunesException(errors.New(response.Status()), message)
	exc.Metadata.SetStatusCode(response.StatusCode())
	exc.Metadata.SetStatus(response.Status())
	exc.Metadata.SetResponseContent(string(response.Body()))
	return exc
}

// WithCause sets the underlying error cause
// Returns exception for method chaining
//
// WithCause 设置底层错误原因
// 返回异常以便方法链式调用
func (e *Exception) WithCause(cause error) *Exception {
	e.Cause = cause
	return e
}

// WithMetadata replaces exception metadata
// Returns exception for method chaining
//
// WithMetadata 替换异常元数据
// 返回异常以便方法链式调用
func (e *Exception) WithMetadata(metadata map[string]string) *Exception {
	e.Metadata = metadata
	return e
}

// String returns formatted string representation of exception
// Includes reason, message, metadata, and cause
//
// String 返回异常的格式化字符串表示
// 包含原因、消息、元数据和错误原因
func (e *Exception) String() string {
	return fmt.Sprintf("errors: reason = %s message = %s metadata = %v cause = %v", e.Reason, e.Message, e.Metadata, e.Cause)
}

// Metadata stores additional exception context as key-value pairs
// Provides type-safe methods for common fields like status codes
//
// Metadata 以键值对形式存储附加异常上下文
// 为状态码等常见字段提供类型安全的方法
type Metadata map[string]string

const statusCodeKey = "thunesStatusCode"

// SetStatusCode stores HTTP status code in metadata
// 将 HTTP 状态码存储到元数据中
func (metadata Metadata) SetStatusCode(statusCode int) {
	metadata[statusCodeKey] = strconv.Itoa(statusCode)
}

// GetStatusCode retrieves HTTP status code from metadata
// Returns 0 if not set
//
// GetStatusCode 从元数据中获取 HTTP 状态码
// 如果未设置则返回 0
func (metadata Metadata) GetStatusCode() int {
	if statusCode, ok := metadata[statusCodeKey]; ok {
		return rese.V1(strconv.Atoi(statusCode)) //因为这个值是在该项目内设置的，而该项目能确保它都是数字字符串，所以可以直接转换
	}
	return 0 // 默认状态码为0
}

const statusKey = "thunesStatus"

// SetStatus stores HTTP status text in metadata
// 将 HTTP 状态文本存储到元数据中
func (metadata Metadata) SetStatus(status string) {
	metadata[statusKey] = status
}

// GetStatus retrieves HTTP status text from metadata
// Returns empty string if not set
//
// GetStatus 从元数据中获取 HTTP 状态文本
// 如果未设置则返回空字符串
func (metadata Metadata) GetStatus() string {
	return metadata[statusKey] // 如果没有设置，则返回空字符串
}

const responseContentKey = "thunesResponseContent"

// SetResponseContent stores HTTP response body in metadata
// 将 HTTP 响应体存储到元数据中
func (metadata Metadata) SetResponseContent(responseContent string) {
	metadata[responseContentKey] = responseContent
}

// GetResponseContent retrieves HTTP response body from metadata
// Returns empty string if not set
//
// GetResponseContent 从元数据中获取 HTTP 响应体
// 如果未设置则返回空字符串
func (metadata Metadata) GetResponseContent() string {
	return metadata[responseContentKey] // 如果没有设置，则返回空字符串
}
