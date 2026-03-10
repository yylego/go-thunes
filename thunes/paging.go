package thunes

import (
	"fmt"
	"strconv"

	restyv2 "github.com/go-resty/resty/v2"
)

// PagingResult represents paged API response result
// Contains data rows and pagination metadata
//
// PagingResult 表示分页 API 响应结果
// 包含数据行和分页元数据
type PagingResult[T any] struct {
	Rows      []T // Data rows in current page // 当前页的数据行
	DataCount int // Total record count // 记录总数
	PageLimit int // Page size limit // 页面大小
	PageIndex int // Current page index // 页码序号
	TotalPage int // Total page count // 页数
}

// parsePagingResponse parses HTTP response headers into paging result
// Extracts pagination metadata from X-Total, X-Page, X-Per-Page, X-Total-Pages headers
//
// parsePagingResponse 将 HTTP 响应头解析为分页结果
// 从 X-Total、X-Page、X-Per-Page、X-Total-Pages 头提取分页元数据
func parsePagingResponse[T any](response *restyv2.Response, rows []*T, apiName string) (*PagingResult[*T], *Exception) {
	dataCount, err := strconv.Atoi(response.Header().Get("X-Total"))
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s]: can not extract total count from headers", apiName))
	}
	pageIndex, err := strconv.Atoi(response.Header().Get("X-Page"))
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s]: can not extract page index from headers", apiName))
	}
	pageSize, err := strconv.Atoi(response.Header().Get("X-Per-Page"))
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s]: can not extract page size from headers", apiName))
	}
	totalPage, err := strconv.Atoi(response.Header().Get("X-Total-Pages"))
	if err != nil {
		return nil, NewThunesException(err, fmt.Sprintf("wrong when calling [%s]: can not extract total pages from headers", apiName))
	}
	result := &PagingResult[*T]{
		Rows:      rows,
		DataCount: dataCount,
		PageLimit: pageSize,
		PageIndex: pageIndex,
		TotalPage: totalPage,
	}
	return result, nil
}
