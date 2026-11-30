package biz

// SendLogChannel is the channel of send log.
type SendLogChannel int

const (
	SendLogChannelNotification SendLogChannel = 1 // 站内信
	SendLogChannelEmail        SendLogChannel = 2 // 邮件
	SendLogChannelSMS          SendLogChannel = 3 // 短信
)

// SendLogStatus is the status of send log.
type SendLogStatus int

const (
	SendLogStatusPending SendLogStatus = 1 // 待发送
	SendLogStatusSending SendLogStatus = 2 // 发送中
	SendLogStatusSuccess SendLogStatus = 3 // 成功
	SendLogStatusFailed  SendLogStatus = 4 // 失败
)

