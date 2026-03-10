package thunes_test

import (
	"os"
	"testing"

	"github.com/yylego/go-thunes/thunes"
	"github.com/stretchr/testify/require"
	"github.com/yylego/must"
)

var caseClient *thunes.Client

// TestMain initializes shared test client for all test cases
// Loads configuration from environment variables
// Client instance is reused across all tests
//
// TestMain 为所有测试用例初始化共享测试客户端
// 从环境变量加载配置
// 客户端实例在所有测试中重用
func TestMain(m *testing.M) {
	// Check if Thunes credentials are configured // 检查 Thunes 凭证是否配置
	if os.Getenv("THUNES_BASE_URL") == "" {
		println("Skipping tests: Thunes credentials not configured")
		os.Exit(0) // Exit with success to skip tests // 成功退出，跳过测试
	}

	thunesClient := thunes.NewClient(&thunes.Config{
		BaseURL:       must.Nice(os.Getenv("THUNES_BASE_URL")),
		RequestKey:    must.Nice(os.Getenv("THUNES_REQUEST_KEY")),
		RequestSecret: must.Nice(os.Getenv("THUNES_REQUEST_SECRET")),
	})

	caseClient = must.Nice(thunesClient) // 这里肯定不是空的，使用这个执行后续的逻辑
	m.Run()
}

// TestNewClient verifies client initialization succeeds
// Ensures client instance is properly created
//
// TestNewClient 验证客户端初始化成功
// 确保客户端实例正确创建
func TestNewClient(t *testing.T) {
	require.NotNil(t, caseClient)
}
