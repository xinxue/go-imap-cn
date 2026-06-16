package imap

// CreateOptions 包含 CREATE 命令的可选参数（RFC 9051 第 6.3.3 节）。
// 允许为新创建的邮箱指定特殊用途属性。
// 要求服务器支持 CREATE-SPECIAL-USE（RFC 6154）。
type CreateOptions struct {
	SpecialUse []MailboxAttr // 特殊用途属性，要求支持 CREATE-SPECIAL-USE
}
