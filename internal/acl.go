// Package internal 提供 ACL（访问控制列表）相关的内部工具函数。
package internal

import (
	"github.com/luhaoyun888/go-imap-cn"
)

func FormatRights(rm imap.RightModification, rs imap.RightSet) string {
	s := ""
	if rm != imap.RightModificationReplace {
		s = string(rm)
	}
	return s + string(rs)
}
