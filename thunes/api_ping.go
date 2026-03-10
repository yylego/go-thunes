package thunes

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yylego/go-thunes/internal/endpoints"
	"github.com/pkg/errors"
)

// PingObject represents health check response from Thunes API
// https://docs.thunes.com/money-transfer/v2/#ping
//
// PingObject 表示 Thunes API 的健康检查响应
type PingObject struct {
	Status string `json:"status"` // Service status, should be "up" // 服务状态，应为 "up"
}

// GetPing performs health check on Thunes API service
// Returns PingObject with status "up" when service is available
//
// GetPing 对 Thunes API 服务执行健康检查
// 当服务可用时返回状态为 "up" 的 PingObject
func (c *Client) GetPing(ctx context.Context) (*PingObject, *Exception) {
	const apiName = "THUNES-PING"
	// THUNES DOC: https://docs.thunes.com/money-transfer/v2/#ping
	uri := endpoints.Ping

	result := &PingObject{}
	response, err := c.restyClient.R().SetContext(ctx).SetResult(result).Get(uri)
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s] API", apiName))
	}
	if response.StatusCode() != http.StatusOK {
		return nil, NewStatusException(apiName, response)
	}
	if result.Status != "up" {
		return nil, NewThunesException(errors.New(result.Status), fmt.Sprintf("wrong when calling [%s] API status=[%s]", apiName, result.Status))
	}
	return result, nil
}
