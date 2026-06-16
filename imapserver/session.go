// Package imapserver 定义 IMAP 服务器的会话接口。
// Session 是任何 IMAP 服务器实现必须满足的核心接口。
package imapserver

import (
	"fmt"

	"github.com/emersion/go-sasl"
	"github.com/luhaoyun888/go-imap-cn"
	"github.com/luhaoyun888/go-imap-cn/internal/imapwire"
)

// errAuthFailed 是一个 IMAP 错误，表示认证失败。
var errAuthFailed = &imap.Error{
	Type: imap.StatusResponseTypeNo,
	Code: imap.ResponseCodeAuthenticationFailed,
	Text: "认证失败",
}

// ErrAuthFailed 在 Session.Login 认证失败时返回。
var ErrAuthFailed = errAuthFailed

// GreetingData 是与 IMAP 问候相关的数据。
type GreetingData struct {
	PreAuth bool // 是否预先认证
}

// NumKind 描述一个数字应如何被解释：可以是序列号或 UID。
type NumKind int

const (
	NumKindSeq = NumKind(imapwire.NumKindSeq) // 序列号类型
	NumKindUID = NumKind(imapwire.NumKindUID) // UID 类型
)

// String 实现 fmt.Stringer 接口。
func (kind NumKind) String() string {
	switch kind {
	case NumKindSeq:
		return "seq" // 返回字符串 "seq"
	case NumKindUID:
		return "uid" // 返回字符串 "uid"
	default:
		panic(fmt.Errorf("imapserver: 未知的 NumKind %d", kind)) // 抛出未知类型错误
	}
}

// wire 返回与 NumKind 相关的 wire 类型。
func (kind NumKind) wire() imapwire.NumKind {
	return imapwire.NumKind(kind)
}

// Session 是 IMAP 服务器会话的核心接口。
// 实现了 RFC 9051 定义的 IMAP4rev2 所有命令。
// 会话的生命周期：创建 -> 登录/认证 -> 选择邮箱 -> 操作消息 -> 关闭。
// 所有方法必须是并发安全的（服务器可能在单个连接上复用多个命令）。
type Session interface {
	Close() error // 关闭会话

	// 未认证状态
	Login(username, password string) error // 登录方法

	// 认证状态
	Select(mailbox string, options *imap.SelectOptions) (*imap.SelectData, error)                       // 选择邮箱
	Create(mailbox string, options *imap.CreateOptions) error                                           // 创建邮箱
	Delete(mailbox string) error                                                                        // 删除邮箱
	Rename(mailbox, newName string) error                                                               // 重命名邮箱
	Subscribe(mailbox string) error                                                                     // 订阅邮箱
	Unsubscribe(mailbox string) error                                                                   // 取消订阅邮箱
	List(w *ListWriter, ref string, patterns []string, options *imap.ListOptions) error                 // 列出邮箱
	Status(mailbox string, options *imap.StatusOptions) (*imap.StatusData, error)                       // 获取邮箱状态
	Append(mailbox string, r imap.LiteralReader, options *imap.AppendOptions) (*imap.AppendData, error) // 追加邮件到邮箱
	Poll(w *UpdateWriter, allowExpunge bool) error                                                      // 获取更新
	Idle(w *UpdateWriter, stop <-chan struct{}) error                                                   // 空闲状态

	// 选择状态
	Unselect() error                                                                                           // 取消选择
	Expunge(w *ExpungeWriter, uids *imap.UIDSet) error                                                         // 清除邮件
	Search(kind NumKind, criteria *imap.SearchCriteria, options *imap.SearchOptions) (*imap.SearchData, error) // 搜索邮件
	Fetch(w *FetchWriter, numSet imap.NumSet, options *imap.FetchOptions) error                                // 获取邮件
	Store(w *FetchWriter, numSet imap.NumSet, flags *imap.StoreFlags, options *imap.StoreOptions) error        // 存储邮件
	Copy(numSet imap.NumSet, dest string) (*imap.CopyData, error)                                              // 复制邮件
}

// SessionNamespace 是扩展的 Session 接口，增加了 NAMESPACE 命令支持（RFC 2342）。
type SessionNamespace interface {
	Session

	// 认证状态
	Namespace() (*imap.NamespaceData, error) // 获取命名空间
}

// SessionMove 是扩展的 Session 接口，增加了 MOVE 命令支持（RFC 6851）。
type SessionMove interface {
	Session

	// 选择状态
	Move(w *MoveWriter, numSet imap.NumSet, dest string) error // 移动邮件
}

// SessionIMAP4rev2 组合了 Session、SessionNamespace 和 SessionMove，
// 是完整的 IMAP4rev2 会话接口。
type SessionIMAP4rev2 interface {
	Session
	SessionNamespace
	SessionMove
}

// SessionSASL 是扩展的 Session 接口，支持自定义 SASL 认证机制。
// 通过 AuthenticateMechanisms 公布支持的机制列表，
// 通过 Authenticate 创建 SASL 服务端进行认证交换。
type SessionSASL interface {
	Session
	AuthenticateMechanisms() []string              // 获取支持的认证机制
	Authenticate(mech string) (sasl.Server, error) // 执行认证
}

// SessionUnauthenticate 是扩展的 Session 接口，增加了 UNAUTHENTICATE 命令支持（RFC 8437）。
type SessionUnauthenticate interface {
	Session

	// 认证状态
	Unauthenticate() error // 执行未认证
}
