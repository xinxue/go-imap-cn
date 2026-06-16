// Package imap 实现 IMAP4rev2 协议（RFC 9051）的核心类型和数据结构。
//
// IMAP（Internet Message Access Protocol，互联网消息访问协议）是用于从邮件服务器获取电子邮件的
// 标准协议。IMAP4rev2 是 IMAP 协议的最新修订版本，整合了 30 年来 IMAP 扩展生态系统中积累的
// 改进，简化了协议实现。
//
// 本包提供客户端和服务器通用的基础类型，包括：
//   - 连接状态管理（ConnState）
//   - 邮箱属性和消息标志（MailboxAttr、Flag）
//   - 消息编号集（SeqSet、UIDSet）
//   - 命令和响应数据结构（各类 Options/Data 类型）
//   - 能力描述和协商（Cap、CapSet）
//   - 体结构解析（BodyStructure 及其子类型）
//   - ACL 权限管理（Right、RightSet）
//   - 搜索条件构造（SearchCriteria）
//
// 本包不包含网络 I/O 逻辑，仅定义协议的数据模型。客户端和服务器实现分别位于
// imapclient 和 imapserver 子包中。
//
// 主要参考规范：
//   - RFC 9051: Internet Message Access Protocol (IMAP) - Version 4rev2
//   - RFC 4314: IMAP4 Access Control List (ACL) Extension
//   - RFC 7162: CONDSTORE and QRESYNC Extensions
//   - RFC 9208: IMAP QUOTA Extension
package imap

import (
	"fmt"
	"io"
)

// ConnState 描述 IMAP 连接的状态机状态。
//
// IMAP 连接在协议生命周期中经历四个状态（RFC 9051 第 3 节）：
//  1. Not Authenticated（未认证）：连接建立后的初始状态
//  2. Authenticated（已认证）：客户端已通过身份验证，可操作邮箱
//  3. Selected（已选中）：客户端已选中某个邮箱，可操作消息
//  4. Logout（登出）：客户端发送了 LOGOUT 命令，连接即将关闭
//
// ConnStateNone 用于表示连接尚未建立的状态。
type ConnState int

const (
	ConnStateNone             ConnState = iota // 无状态
	ConnStateNotAuthenticated                  // 未认证
	ConnStateAuthenticated                     // 已认证
	ConnStateSelected                          // 已选择
	ConnStateLogout                            // 登出
)

// String 实现 fmt.Stringer 接口。
func (state ConnState) String() string {
	switch state {
	case ConnStateNone:
		return "none" // 无状态
	case ConnStateNotAuthenticated:
		return "not authenticated" // 未认证
	case ConnStateAuthenticated:
		return "authenticated" // 已认证
	case ConnStateSelected:
		return "selected" // 已选择
	case ConnStateLogout:
		return "logout" // 登出
	default:
		panic(fmt.Errorf("imap: unknown connection state %v", int(state))) // 未知状态
	}
}

// MailboxAttr 是邮箱属性（Mailbox Attribute）。
//
// 邮箱属性用于描述邮箱的特征，在 LIST 命令的响应中返回。
// 详细定义参见 RFC 9051 第 7.3.1 节。
//
// 属性分为两类：
//   - 基础属性：描述邮箱的选择性、层级关系、订阅状态等
//   - 角色属性（特殊用途属性）：标识邮箱的预期用途（如草稿、收件箱等，RFC 6154）
type MailboxAttr string

const (
	// 基础属性

	// MailboxAttrNonExistent 表示该邮箱名称实际上并不存在。
	MailboxAttrNonExistent MailboxAttr = "\\NonExistent" // 不存在
	// MailboxAttrNoInferiors 表示该邮箱名下不能创建任何子邮箱。
	MailboxAttrNoInferiors MailboxAttr = "\\Noinferiors" // 无下级
	// MailboxAttrNoSelect 表示该邮箱不能被 SELECT/EXAMINE 选中（仅作为层级容器）。
	MailboxAttrNoSelect MailboxAttr = "\\Noselect" // 不可选择
	// MailboxAttrHasChildren 表示该邮箱有子邮箱。
	MailboxAttrHasChildren MailboxAttr = "\\HasChildren" // 有子项
	// MailboxAttrHasNoChildren 表示该邮箱没有子邮箱。
	MailboxAttrHasNoChildren MailboxAttr = "\\HasNoChildren" // 无子项
	// MailboxAttrMarked 表示邮箱被标记为有"有趣"的消息（自上次选中以来有新消息）。
	MailboxAttrMarked MailboxAttr = "\\Marked" // 已标记
	// MailboxAttrUnmarked 表示邮箱没有新消息，无需特别关注。
	MailboxAttrUnmarked MailboxAttr = "\\Unmarked" // 未标记
	// MailboxAttrSubscribed 表示邮箱已被客户端订阅。
	MailboxAttrSubscribed MailboxAttr = "\\Subscribed" // 已订阅
	// MailboxAttrRemote 表示邮箱位于远程服务器上。
	MailboxAttrRemote MailboxAttr = "\\Remote" // 远程

	// 角色属性（即"特殊用途"属性，RFC 6154）

	// MailboxAttrAll 表示包含所有消息的聚合视图。
	MailboxAttrAll MailboxAttr = "\\All" // 全部
	// MailboxAttrArchive 表示用于归档已处理消息的邮箱。
	MailboxAttrArchive MailboxAttr = "\\Archive" // 档案
	// MailboxAttrDrafts 表示用于存储草稿消息的邮箱。
	MailboxAttrDrafts MailboxAttr = "\\Drafts" // 草稿
	// MailboxAttrFlagged 表示包含已标记重要消息的邮箱。
	MailboxAttrFlagged MailboxAttr = "\\Flagged" // 标记
	// MailboxAttrJunk 表示用于存储垃圾/可疑消息的邮箱。
	MailboxAttrJunk MailboxAttr = "\\Junk" // 垃圾
	// MailboxAttrSent 表示用于存储已发送消息副本的邮箱。
	MailboxAttrSent MailboxAttr = "\\Sent" // 已发送
	// MailboxAttrTrash 表示用于存储即将删除的消息的邮箱。
	MailboxAttrTrash MailboxAttr = "\\Trash" // 垃圾箱
	// MailboxAttrImportant 表示包含重要消息的邮箱（RFC 8457）。
	MailboxAttrImportant MailboxAttr = "\\Important" // 重要（RFC 8457）
)

// Flag 是消息标志（Message Flag）。
//
// 消息标志用于标记消息的状态或属性。IMAP 定义了系统标志（以反斜杠开头）和
// 关键字标志（用户/服务器自定义）。详细定义参见 RFC 9051 第 2.3.2 节。
//
// 以 "$" 开头的标志是常用关键字标志，在 IMAP 生态中广泛使用（非标准系统标志）。
type Flag string

const (
	// 系统标志（RFC 9051 第 2.3.2 节）

	// FlagSeen 表示消息已被阅读。
	FlagSeen Flag = "\\Seen" // 已读
	// FlagAnswered 表示消息已被回复。
	FlagAnswered Flag = "\\Answered" // 已回复
	// FlagFlagged 表示消息已被特殊标记以引起注意。
	FlagFlagged Flag = "\\Flagged" // 已标记
	// FlagDeleted 表示消息被标记为删除（将在 EXPUNGE 时永久删除）。
	FlagDeleted Flag = "\\Deleted" // 已删除
	// FlagDraft 表示消息是草稿。
	FlagDraft Flag = "\\Draft" // 草稿

	// 常用关键字标志（以 "$" 开头）

	// FlagForwarded 表示消息已被转发。
	FlagForwarded Flag = "$Forwarded" // 已转发
	// FlagMDNSent 表示消息处理通知（MDN）已发送。
	FlagMDNSent Flag = "$MDNSent" // 消息处理通知已发送
	// FlagJunk 表示消息被标记为垃圾邮件。
	FlagJunk Flag = "$Junk" // 垃圾
	// FlagNotJunk 表示消息已被确认为非垃圾邮件。
	FlagNotJunk Flag = "$NotJunk" // 非垃圾
	// FlagPhishing 表示消息可能是钓鱼攻击。
	FlagPhishing Flag = "$Phishing" // 钓鱼
	// FlagImportant 表示消息被标记为重要（RFC 8457）。
	FlagImportant Flag = "$Important" // 重要（RFC 8457）

	// 永久标志

	// FlagWildcard 是通配符标志 "\\*"，在 SEARCH 等命令中表示匹配所有标志。
	FlagWildcard Flag = "\\*" // 通配符
)

// LiteralReader 是 IMAP 字面量（literal）数据的读取器接口。
//
// 字面量是 IMAP 协议中传输大量数据的方式：发送方先发送字节数，等待接收方确认后
// 再发送实际数据。LiteralReader 同时实现了 io.Reader 接口和 Size() 方法，
// 调用方应读取至 io.EOF，然后可调用 Size() 获取总大小。
type LiteralReader interface {
	io.Reader    // 实现 io.Reader 接口，用于逐字节读取字面量数据
	Size() int64 // 返回字面量的总大小（字节数）
}

// UID 是消息的唯一标识符（Unique Identifier），底层为 uint32。
//
// IMAP 为每条消息分配一个 UID，在邮箱生命周期内全局唯一且严格递增。
// UID 与消息序列号（Message Sequence Number）不同，后者仅标识消息在
// 当前邮箱选中期间的相对位置，可能因 EXPUNGE 而改变。
//
// UIDValidity 用于检测 UID 是否仍然有效（见 SelectData.UIDValidity）。
// 参见 RFC 9051 第 2.3.1.1 节。
type UID uint32
