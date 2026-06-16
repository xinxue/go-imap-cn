package imap

// NamespaceData 是 NAMESPACE 命令（RFC 2342）返回的数据。
// 包含三个命名空间列表：Personal（个人）、Other（其他用户）、Shared（共享）。
type NamespaceData struct {
	Personal []NamespaceDescriptor // 用户个人命名空间的描述
	Other    []NamespaceDescriptor // 其他命名空间的描述
	Shared   []NamespaceDescriptor // 共享命名空间的描述
}

// NamespaceDescriptor 描述一个 IMAP 命名空间（RFC 2342）。
// Prefix 是命名空间前缀字符串，Delim 是层级分隔符。
type NamespaceDescriptor struct {
	Prefix string // 命名空间的前缀
	Delim  rune   // 命名空间的分隔符
}
