package imap

// StoreOptions 包含 STORE 命令的可选参数（RFC 9051 第 6.3.5 节）。
// UnchangedSince 用于条件存储（CONDSTORE，RFC 7162）：仅当消息的 ModSeq 不高于指定值时执行操作。
type StoreOptions struct {
	UnchangedSince uint64 // 要求 CONDSTORE
}

// StoreFlagsOp 表示 STORE 命令中的标志操作类型（RFC 9051 第 6.3.5 节）。
type StoreFlagsOp int

const (
	StoreFlagsSet StoreFlagsOp = iota // 设置标志
	StoreFlagsAdd                     // 添加标志
	StoreFlagsDel                     // 删除标志
)

// StoreFlags 描述 STORE 命令中的标志修改操作。
// Op 指定操作类型（SET/ADD/DEL），Silent 控制是否返回更新后的标志值。
type StoreFlags struct {
	Op     StoreFlagsOp // 操作类型
	Silent bool         // 是否静默操作
	Flags  []Flag       // 要修改的标志
}
