package email

import "fmt"

func (es *EmailSender) TextSubscribeTemplate(t string) (string, string) {
	// 订阅状态邮件通知：订阅成功与取消订阅各一条。
	switch t {
	case "Subscribe":
		return es.textSubscribeMessage()
	case "Unsubscribe":
		return es.textUnsubscribeMessage()
	default:
		return "", ""
	}
}

func (es *EmailSender) textSubscribeMessage() (string, string) {
	subject := "Noviterra 博客订阅"
	body := "您好，\n\n" +
		"感谢您订阅 Noviterra！我们已收到您的订阅，后续站点更新和文章推送会及时发送到您的邮箱。\n\n" +
		"如后续不再需要接收推送，可在邮件内找到退订链接。如有疑问，欢迎随时联系我们。\n\n" +
		"Noviterra"

	return subject, body
}

func (es *EmailSender) textUnsubscribeMessage() (string, string) {
	subject := "已取消 Noviterra 博客订阅"
	body := "您好，\n\n" +
		"您已成功取消 Noviterra 博客订阅，后续将不再向该邮箱推送文章更新通知。\n\n" +
		"如果之后想重新订阅，欢迎再次访问 Noviterra。如有疑问，欢迎随时联系我们。\n\n" +
		"Noviterra"
	return subject, body
}

func (es *EmailSender) TextPublishArticleTemplate(title, information string) (string, string) {
	subject := fmt.Sprintf("Noviterra 新文章发布：%s", title)
	body := fmt.Sprintf("您好，\n\n"+
		"Noviterra 发布了新文章：\n\n"+
		"%s\n\n"+
		"文章简介：\n%s\n\n"+
		"欢迎前往博客阅读。\n\n"+
		"如果不想继续接收推送，可在邮件内找到退订链接。如有疑问，欢迎随时联系我们。\n\n"+
		"Noviterra", title, information)
	return subject, body
}
