package email

import "fmt"

func (es *EmailSender) TextEmailEditor(verificationCode, t string) (string, string) {
	switch t {
	case "login":
		return es.loginTextEmailEditor(verificationCode)
	case "register":
		return es.registerTextEmailEditor(verificationCode)
	case "forget_password":
		return es.forgetPasswordEditor(verificationCode)
	case "change_password":
		return es.changePasswordEditor(verificationCode)
	default:
		return "", ""
	}
}

func (es *EmailSender) registerTextEmailEditor(verificationCode string) (string, string) {
	subject := "Noviterra注册验证码"
	body := fmt.Sprintf("您好，\n\n"+
		"您正在进行 Noviterra 账号注册，验证码为：\n\n"+
		"%s\n\n"+
		"验证码 5 分钟内有效。请勿向任何人泄露，如非本人操作，请忽略此邮件。\n\n"+
		"Noviterra", verificationCode)

	return subject, body
}

func (es *EmailSender) loginTextEmailEditor(verificationCode string) (string, string) {
	subject := "Noviterra登录验证码"
	body := fmt.Sprintf("您好，\n\n"+
		"您正在进行 Noviterra 账号登录验证，验证码为：\n\n"+
		"%s\n\n"+
		"验证码 5 分钟内有效。请勿向任何人泄露，如非本人操作，请忽略此邮件。\n\n"+
		"Noviterra", verificationCode)

	return subject, body
}

func (es *EmailSender) forgetPasswordEditor(verificationCode string) (string, string) {
	subject := "Noviterra密码找回验证码"
	body := fmt.Sprintf("您好，\n\n"+
		"您正在进行 Noviterra 密码找回，验证码为：\n\n"+
		"%s\n\n"+
		"验证码 5 分钟内有效。请勿向任何人泄露，如非本人操作，请忽略此邮件。\n\n"+
		"Noviterra", verificationCode)

	return subject, body
}

func (es *EmailSender) changePasswordEditor(verificationCode string) (string, string) {
	subject := "Noviterra密码修改验证码"
	body := fmt.Sprintf("您好，\n\n"+
		"您正在进行 Noviterra 密码修改，验证码为：\n\n"+
		"%s\n\n"+
		"验证码 5 分钟内有效。请勿向任何人泄露，如非本人操作，请忽略此邮件。\n\n"+
		"Noviterra", verificationCode)

	return subject, body
}
