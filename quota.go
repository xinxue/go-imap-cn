package imap

// QuotaResourceType 表示 IMAP QUOTA 扩展（RFC 9208 第 5 节）中定义的资源类型。
// 用于标识配额限制所适用的资源（存储、消息数、邮箱数等）。
type QuotaResourceType string

const (
	QuotaResourceStorage           QuotaResourceType = "STORAGE"            // 存储资源类型
	QuotaResourceMessage           QuotaResourceType = "MESSAGE"            // 消息资源类型
	QuotaResourceMailbox           QuotaResourceType = "MAILBOX"            // 邮箱资源类型
	QuotaResourceAnnotationStorage QuotaResourceType = "ANNOTATION-STORAGE" // 注释存储资源类型
)
