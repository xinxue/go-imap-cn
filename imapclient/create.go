package imapclient

import (
	"github.com/luhaoyun888/go-imap-cn"
)

// Create 发送 CREATE 命令（RFC 9051 第 6.3.3 节）。
// 在服务器上创建新邮箱。options 中的 SpecialUse 字段
// 可指定特殊用途属性（需 CREATE-SPECIAL-USE 扩展，RFC 6154）。
func (c *Client) Create(mailbox string, options *imap.CreateOptions) *Command {
	cmd := &Command{}                    // 创建一个新的 Command 实例
	enc := c.beginCommand("CREATE", cmd) // 开始 CREATE 命令
	enc.SP().Mailbox(mailbox)            // 设置邮箱名称

	if options != nil && len(options.SpecialUse) > 0 { // 检查是否有特殊用途选项
		enc.SP().Special('(').Atom("USE").SP().List(len(options.SpecialUse), func(i int) { // 开始特殊用途列表
			enc.MailboxAttr(options.SpecialUse[i]) // 添加每个特殊用途
		}).Special(')') // 结束特殊用途列表
	}
	enc.end()  // 结束命令
	return cmd // 返回 CREATE 命令实例
}
