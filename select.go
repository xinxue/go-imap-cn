package imap

// SelectOptions 包含 SELECT/EXAMINE 命令的可选参数（RFC 9051 第 6.3.1 节）。
// ReadOnly 为 true 时发送 EXAMINE（只读选中），CondStore 启用条件存储。
type SelectOptions struct {
	ReadOnly  bool // 是否以只读模式选择邮箱
	CondStore bool // 是否使用条件存储，要求支持 CONDSTORE
}

// SelectData 是 SELECT/EXAMINE 命令成功执行后返回的邮箱信息（RFC 9051 第 6.3.1 节）。
// Flags 和 PermanentFlags 描述邮箱的标志集合，NumMessages 为 EXISTS 计数。
// UIDNext 和 UIDValidity 用于 UID 同步，HighestModSeq 要求 CONDSTORE 扩展。
//
// 注：在旧的 RFC 2060 中，PermanentFlags、UIDNext 和 UIDValidity 是可选的。
type SelectData struct {
	// 此邮箱定义的标志
	Flags []Flag // 邮箱的标志集合
	// 客户端可以永久更改的标志
	PermanentFlags []Flag // 客户端可永久更改的标志集合
	// 此邮箱中的邮件数量（即 "EXISTS"）
	NumMessages uint32 // 邮件总数
	UIDNext     UID    // 下一个 UID
	UIDValidity uint32 // UID 有效性

	List *ListData // 返回列表数据，要求支持 IMAP4rev2

	HighestModSeq uint64 // 最高的修改序列号，要求支持 CONDSTORE
}
