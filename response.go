package imap

import (
	"fmt"
	"strings"
)

// StatusResponseType 是 IMAP 状态响应的类型（RFC 9051 第 7.1 节）。
// 状态响应用于告知客户端命令的执行结果。
type StatusResponseType string

const (
	StatusResponseTypeOK      StatusResponseType = "OK"      // 表示请求成功
	StatusResponseTypeNo      StatusResponseType = "NO"      // 表示请求失败
	StatusResponseTypeBad     StatusResponseType = "BAD"     // 表示请求无效
	StatusResponseTypePreAuth StatusResponseType = "PREAUTH" // 表示已预先授权
	StatusResponseTypeBye     StatusResponseType = "BYE"     // 表示会话结束
)

// ResponseCode 是 IMAP 状态响应的附加代码（RFC 9051 第 7.1 节）。
// 响应代码提供比简单的 OK/NO/BAD 更详细的执行信息。
type ResponseCode string

const (
	ResponseCodeAlert                ResponseCode = "ALERT"                // 警告
	ResponseCodeAlreadyExists        ResponseCode = "ALREADYEXISTS"        // 已存在
	ResponseCodeAuthenticationFailed ResponseCode = "AUTHENTICATIONFAILED" // 身份验证失败
	ResponseCodeAuthorizationFailed  ResponseCode = "AUTHORIZATIONFAILED"  // 授权失败
	ResponseCodeBadCharset           ResponseCode = "BADCHARSET"           // 字符集错误
	ResponseCodeCannot               ResponseCode = "CANNOT"               // 无法执行
	ResponseCodeClientBug            ResponseCode = "CLIENTBUG"            // 客户端错误
	ResponseCodeContactAdmin         ResponseCode = "CONTACTADMIN"         // 联系管理员
	ResponseCodeCorruption           ResponseCode = "CORRUPTION"           // 数据损坏
	ResponseCodeExpired              ResponseCode = "EXPIRED"              // 过期
	ResponseCodeHasChildren          ResponseCode = "HASCHILDREN"          // 有子项
	ResponseCodeInUse                ResponseCode = "INUSE"                // 正在使用
	ResponseCodeLimit                ResponseCode = "LIMIT"                // 限制
	ResponseCodeNonExistent          ResponseCode = "NONEXISTENT"          // 不存在
	ResponseCodeNoPerm               ResponseCode = "NOPERM"               // 无权限
	ResponseCodeOverQuota            ResponseCode = "OVERQUOTA"            // 超出配额
	ResponseCodeParse                ResponseCode = "PARSE"                // 解析错误
	ResponseCodePrivacyRequired      ResponseCode = "PRIVACYREQUIRED"      // 需要隐私
	ResponseCodeServerBug            ResponseCode = "SERVERBUG"            // 服务器错误
	ResponseCodeTryCreate            ResponseCode = "TRYCREATE"            // 尝试创建
	ResponseCodeUnavailable          ResponseCode = "UNAVAILABLE"          // 不可用
	ResponseCodeUnknownCTE           ResponseCode = "UNKNOWN-CTE"          // 未知内容传输编码

	// METADATA
	ResponseCodeTooMany   ResponseCode = "TOOMANY"   // 太多
	ResponseCodeNoPrivate ResponseCode = "NOPRIVATE" // 无法访问私人元数据

	// APPENDLIMIT
	ResponseCodeTooBig ResponseCode = "TOOBIG" // 太大
)

// StatusResponse 是 IMAP 状态响应，由标签、类型、可选的响应代码和文本组成。
//
// 参见 RFC 9051 第 7.1 节。
type StatusResponse struct {
	Type StatusResponseType // 状态响应类型
	Code ResponseCode       // 响应代码
	Text string             // 额外信息
}

// Error 是由 IMAP 状态响应（NO 或 BAD）引起的错误类型。
// 该类型包装了 StatusResponse，实现了 Go 的 error 接口。
type Error StatusResponse

var _ error = (*Error)(nil)

// Error 实现了 error 接口。
func (err *Error) Error() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "imap: %v", err.Type) // 输出状态类型
	if err.Code != "" {
		fmt.Fprintf(&sb, " [%v]", err.Code) // 输出响应代码
	}
	text := err.Text
	if text == "" {
		text = "<unknown>" // 如果文本为空，设置为未知
	}
	fmt.Fprintf(&sb, " %v", text) // 输出额外信息
	return sb.String()
}
