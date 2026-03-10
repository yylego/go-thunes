[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/go-thunes/release.yml?branch=main&label=BUILD)](https://github.com/yylego/go-thunes/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/go-thunes)](https://pkg.go.dev/github.com/yylego/go-thunes)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/go-thunes/main.svg)](https://coveralls.io/github/yylego/go-thunes?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.24--1.25-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/go-thunes.svg)](https://github.com/yylego/go-thunes/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/go-thunes)](https://goreportcard.com/report/github.com/yylego/go-thunes)

<p align="center">
  <img
    alt="thunes logo"
    src="assets/thunes-logo.png"
    style="max-height: 500px; width: auto; max-width: 100%;"
  />
</p>

# go-thunes

[Thunes](https://www.thunes.com) 汇款转账 API 的 Go SDK。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->
## 英文文档

[ENGLISH README](README.md)
<!-- TEMPLATE (ZH) END: LANGUAGE NAVIGATION -->

## 核心特性

🌍 **全球汇款转账**: 通过移动钱包、银行账户和现金提取向 130+ 个国家汇款
💱 **报价管理**: 在创建交易前锁定汇率并计算手续费
🔄 **交易生命周期**: 从报价到确认的完整交易流程，支持状态跟踪
💰 **余额监控**: 跟踪不同货币的可用、待处理和信贷额度余额
🏦 **支付方信息**: 获取支付方数据（银行和移动钱包）支持筛选
⚡ **自动重试**: 内置退避机制，应对网络问题

## 安装

```bash
go get github.com/yylego/go-thunes
```

## 前置条件

- Thunes API 凭证（Base URL、Request Token、Request Secret）
- 配置测试环境变量：
  ```bash
  export THUNES_BASE_URL="https://api.thunes.com"
  export THUNES_REQUEST_KEY="your-request-key"
  export THUNES_REQUEST_SECRET="your-request-secret"
  ```

## 使用方法

从报价到确认的完整交易流程：

```go
package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"os"

	"github.com/yylego/go-thunes/thunes"
	"github.com/google/uuid"
	"github.com/yylego/must"
)

func main() {
	// 初始化客户端
	client := thunes.NewClient(&thunes.Config{
		BaseURL:       must.Nice(os.Getenv("THUNES_BASE_URL")),
		RequestKey:    must.Nice(os.Getenv("THUNES_REQUEST_KEY")),
		RequestSecret: must.Nice(os.Getenv("THUNES_REQUEST_SECRET")),
	})

	ctx := context.Background()

	// 生成唯一 ID
	quotationID := newUUID()

	// 步骤 1: 创建报价
	quotation, exc := client.CreateQuotation(ctx, &thunes.CreateQuotationParam{
		ExternalID:      quotationID,
		PayerID:         "3460",
		Mode:            thunes.DestinationAmount,
		TransactionType: "C2C",
		Source: &thunes.SourceInput{
			CountryIsoCode: "KHM",
			Currency:       "USD",
		},
		Destination: &thunes.DestinationInput{
			Amount:   "100",
			Currency: "CNY",
		},
	})
	if exc != nil {
		log.Fatal(exc)
	}
	fmt.Printf("报价已创建: %s\n", quotation.ExternalID)

	// 步骤 2: 查询报价
	quotation, exc = client.GetQuotation(ctx, quotationID)
	if exc != nil {
		log.Fatal(exc)
	}
	fmt.Printf("报价已查询: 汇率=%s\n", quotation.WholesaleFxRate)

	// 步骤 3: 创建交易
	transactionID := newUUID()
	transaction, exc := client.CreateTransaction(ctx, quotationID, &thunes.CreateTransactionParam{
		ExternalID: transactionID,
		CreditPartyIdentifier: map[string]string{
			"msisdn": "+86xxxxxxxxxx",
		},
		Beneficiary: map[string]string{
			"lastname":  "Zhang",
			"firstname": "San",
		},
		Sender: map[string]string{
			"lastname":         "Li",
			"firstname":        "Si",
			"country_of_birth": "CHN",
			"nationality":      "CHN",
		},
		PurposeOfRemittance: "PERSONAL_TRANSFER",
		CallbackUrl:         "https://your-callback-url.com/webhook",
	})
	if exc != nil {
		log.Fatal(exc)
	}
	fmt.Printf("交易已创建: %s\n", transaction.ExternalID)

	// 步骤 4: 查询交易
	transaction, exc = client.GetTransaction(ctx, transactionID)
	if exc != nil {
		log.Fatal(exc)
	}
	fmt.Printf("交易状态: %s\n", transaction.StatusMessage)

	// 步骤 5: 确认交易
	transaction, exc = client.ConfirmTransaction(ctx, transactionID)
	if exc != nil {
		log.Fatal(exc)
	}
	fmt.Printf("交易已确认: %s\n", transaction.StatusMessage)

	// 步骤 6: 检查最终状态
	transaction, exc = client.GetTransaction(ctx, transactionID)
	if exc != nil {
		log.Fatal(exc)
	}
	fmt.Printf("最终状态: %s (类别: %s)\n", transaction.StatusMessage, transaction.StatusClass)
}

func newUUID() string {
	u := uuid.New()
	return hex.EncodeToString(u[:])
}
```

⬆️ **源码:** [源码](internal/demos/demo1x/main.go)

## API 参考

- `GetPing()` - 健康检查端点
- `CreateQuotation()` - 创建锁定汇率的报价
- `GetQuotation()` - 使用外部 ID 查询报价
- `CreateTransaction()` - 从报价创建交易
- `GetTransaction()` - 使用外部 ID 查询交易
- `ConfirmTransaction()` - 确认交易并进行转账
- `GetBalances()` - 获取不同货币的账户余额
- `GetPayers()` - 获取支付方选项（银行和钱包）
- `GetPayerRates()` - 使用指定货币获取支付方汇率
- `GetCountries()` - 获取支持的国家

## 重要说明

- **报价过期**: 报价在 24 小时后过期（标准行为）
- **两步交易**: 必须先调用 `CreateTransaction()` 再调用 `ConfirmTransaction()`
- **外部 ID**: 创建每个报价和交易时必须使用唯一 ID
- **回调 URL**: 配置 webhook 端点以接收交易状态更新
- **余额管理**: `ConfirmTransaction()` 将资金从可用余额移至待处理余额
- **测试**: 使用 `if false {}` 块包裹测试代码，防止实际转账

## 官方文档

- [Thunes 平台](https://www.thunes.com)
- [Thunes API 文档](https://docs.thunes.com/)
- [汇款转账 API v2](https://docs.thunes.com/money-transfer/v2/#getting-started)

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-09-26 07:39:27.188023 +0000 UTC -->

## 📄 许可证类型

MIT 许可证。详见 [LICENSE](LICENSE)。

---

## 🤝 项目贡献

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **发现问题？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **功能建议？** 创建 issue 讨论您的想法
- 📖 **文档疑惑？** 报告问题，帮助我们改进文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，帮助我们优化性能
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改并编写全面的测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：为面向用户的更改更新文档，并使用有意义的提交消息
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）确保向后兼容的代码
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来为此项目做出贡献。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) END: STANDARD PROJECT FOOTER -->

---

## GitHub 标星点赞

[![Stargazers](https://starchart.cc/yylego/go-thunes.svg?variant=adaptive)](https://starchart.cc/yylego/go-thunes)
