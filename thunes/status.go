package thunes

// StatusMessageEnum represents transaction status with class code
// Maps status codes to status names
//
// StatusMessageEnum 表示带有类别代码的交易状态
// 将状态代码映射到状态名称
type StatusMessageEnum struct {
	StatusClass string // Status class code (1-9) // 状态类别代码（1-9）
	MessageEnum string // Status name in uppercase // 大写状态名称
}

// StatusMessageEnums contains all predefined transaction status mappings
// Represents transaction lifecycle stages from creation to completion
// Provides convenient access to status information
//
// StatusMessageEnums 包含所有预定义的交易状态映射
// 表示从创建到完成的交易生命周期阶段
// 提供对状态信息的便捷访问
var StatusMessageEnums = struct {
	Created   StatusMessageEnum // Transaction created, details submitted // 交易已创建，详情已提交
	Confirmed StatusMessageEnum // Transaction confirmed, funds blocked // 交易已确认，资金已冻结
	Rejected  StatusMessageEnum // Transaction rejected by system // 交易被系统拒绝
	Cancelled StatusMessageEnum // Transaction cancelled by user // 交易被用户取消
	Submitted StatusMessageEnum // Transaction submitted to payer // 交易已提交给支付方
	Available StatusMessageEnum // Funds available for pickup // 资金可供提取
	Completed StatusMessageEnum // Transaction successfully completed // 交易成功完成
	Reversed  StatusMessageEnum // Transaction reversed/refunded // 交易已撤销/退款
	Declined  StatusMessageEnum // Transaction declined by payer // 交易被支付方拒绝
}{
	Created: StatusMessageEnum{
		StatusClass: "1",
		MessageEnum: "CREATED",
	},
	Confirmed: StatusMessageEnum{
		StatusClass: "2",
		MessageEnum: "CONFIRMED",
	},
	Rejected: StatusMessageEnum{
		StatusClass: "3",
		MessageEnum: "REJECTED",
	},
	Cancelled: StatusMessageEnum{
		StatusClass: "4",
		MessageEnum: "CANCELLED",
	},
	Submitted: StatusMessageEnum{
		StatusClass: "5",
		MessageEnum: "SUBMITTED",
	},
	Available: StatusMessageEnum{
		StatusClass: "6",
		MessageEnum: "AVAILABLE",
	},
	Completed: StatusMessageEnum{
		StatusClass: "7",
		MessageEnum: "COMPLETED",
	},
	Reversed: StatusMessageEnum{
		StatusClass: "8",
		MessageEnum: "REVERSED",
	},
	Declined: StatusMessageEnum{
		StatusClass: "9",
		MessageEnum: "DECLINED",
	},
}
