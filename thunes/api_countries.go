package thunes

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yylego/go-thunes/internal/endpoints"
	"github.com/yylego/must/mustnum"
)

// CountryObject represents country information
// https://docs.thunes.com/money-transfer/v2/#country
//
// CountryObject 表示国家信息
type CountryObject struct {
	IsoCode string `json:"iso_code"` // Country ISO code // 国家 ISO 代码
	Name    string `json:"name"`     // Country name // 国家名称
}

// GetCountries retrieves paginated list of supported countries
// Returns country information with ISO codes and names
//
// GetCountries 获取支持的国家分页列表
// 返回包含 ISO 代码和名称的国家信息
func (c *Client) GetCountries(ctx context.Context, pageNum int, pageSize int) (*PagingResult[*CountryObject], *Exception) {
	mustnum.Positive(pageNum) // THUNES服务接收的页码只能从1开始
	mustnum.Positive(pageSize)

	const apiName = "THUNES-GET-COUNTRIES"
	// THUNES DOC: https://docs.thunes.com/money-transfer/v2/#countries
	uri := fmt.Sprintf(endpoints.Countries, pageNum, pageSize)

	var rows []*CountryObject
	response, err := c.restyClient.R().SetContext(ctx).SetResult(&rows).Get(uri)
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s] API", apiName))
	}
	if response.StatusCode() != http.StatusOK {
		return nil, NewStatusException(apiName, response)
	}
	return parsePagingResponse(response, rows, apiName)
}
