package email

import "fmt"

func (es *EmailSender) TextFriendLinkEmail(link, t string) (string, string) {
	// 友链结果邮件通知：申请后发送一条、申请成功后发送一条、申请失败发送一条、被下架发送一条
	switch t {
	case "apply":
		return es.TextApplyFriendLinkMessage(link)
	case "success":
		return es.TextApplyFriendLinkSuccessMessage(link)
	case "fail", "cancel":
		return es.TextFriendLinkIsCancledMessage(link)
	default:
		return "", ""
	}
}

func (es *EmailSender) TextApplyFriendLinkMessage(link string) (string, string) {
	subject := "Noviterra友链申请进度"
	body := fmt.Sprintf("您好，\n\n"+
		"感谢您对 Noviterra 的信任与支持！您的友链申请已收到：\n\n"+
		"%s\n\n"+
		"我们将加急审核您的网站内容。审核完成后，我们会在第一时间通过邮件告知您审核结果，请您耐心等待。\n\n"+
		"如有疑问，欢迎随时联系我们。\n\n"+
		"Noviterra", link)

	return subject, body
}

func (es *EmailSender) TextApplyFriendLinkSuccessMessage(link string) (string, string) {
	subject := "Noviterra友链申请通过"
	body := fmt.Sprintf("您好，\n\n"+
		"恭喜！您的友链申请已审核通过，以下网站已成功展示在 Noviterra 友链页面中：\n\n"+
		"%s\n\n"+
		"感谢您的支持，期待双方共同成长。如有任何变动，请及时联系我们。\n\n"+
		"Noviterra", link)

	return subject, body
}

func (es *EmailSender) TextFriendLinkIsCancledMessage(link string) (string, string) {
	subject := "Noviterra友链状态变更"
	body := fmt.Sprintf("您好，\n\n"+
		"您的友链未通过审核已被取消。可能原因为：您的网站\n\n"+
		"%s\n\n"+
		"长时间无法访问、友链失效，或不再符合 Noviterra 友链收录标准。\n\n"+
		"如需重新申请，欢迎再次提交友链申请。\n\n"+
		"Noviterra", link)

	return subject, body
}
