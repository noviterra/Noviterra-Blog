package logic

import (
	"context"

	"Noviterra/server/app/notice/noticerpc/internal/svc"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/shared/errcode"
)

type SendVerificationCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendVerificationCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendVerificationCodeLogic {
	return &SendVerificationCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 身份验证需要的邮箱验证码验证
func (l *SendVerificationCodeLogic) SendVerificationCode(in *noticerpc.SendVerificationCodeRequest) (*noticerpc.Response, error) {
	// todo: add your logic here and delete this line
	resp := new(noticerpc.Response)
	// 检查邮箱是否存在
	emailExist, err := l.svcCtx.IdentityRepository.CheckEmailExists(l.ctx, in.Email)
	if err != nil {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "数据库操作异常！", errcode.InvalidParam, errcode.Failed)
	}
	// 对于注册 需要保证邮箱不存在 即没有注册过账号
	if in.Type == "register" {
		if emailExist {
			return l.svcCtx.NoticeResponse.FailResponse(resp, "邮箱已经注册过账号！", errcode.InvalidParam, errcode.Failed)
		}
	} else {
		// 对于其他则需要保证邮箱已经注册过账号
		if !emailExist {
			return l.svcCtx.NoticeResponse.FailResponse(resp, "邮箱尚未注册账号！", errcode.InvalidParam, errcode.Failed)
		}
	}

	// 缓存查询 限制一分钟内只可以发送一次
	ok, err := l.svcCtx.NoticeCache.LimitVerificationCode(l.ctx, in.Email)
	if err != nil {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "验证码发送失败！", errcode.InvalidParam, errcode.Failed)
	}
	if !ok {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "验证码发送频繁！", errcode.InvalidParam, errcode.Failed)
	}

	// 生成验证码
	verificationCode, err := l.svcCtx.CommonUtils.GenerateVerificationCode()
	if err != nil {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "验证码生成失败！", errcode.InvalidParam, errcode.Failed)
	}
	// 存入缓存中 五分钟有效
	err = l.svcCtx.NoticeCache.StoreVerificationCode(l.ctx, in.Email, in.Type, verificationCode)
	if err != nil { // 存入失败则后续的验证工作也无法进行 直接报错
		return l.svcCtx.NoticeResponse.FailResponse(resp, "邮件发送异常，请重新发送验证码！", errcode.InvalidParam, errcode.Failed)
	}

	// 发送验证码
	emailSubject, emailBody := l.svcCtx.EmailSender.TextEmailEditor(verificationCode, in.Type)
	if emailSubject == "" || emailBody == "" {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "验证码发送失败！", errcode.InvalidParam, errcode.Failed)
	}
	err = l.svcCtx.EmailSender.SendTextEmails([]string{in.Email}, emailSubject, emailBody)
	if err != nil {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "验证码发送失败！", errcode.InvalidParam, errcode.Failed)

	}

	return l.svcCtx.NoticeResponse.SuccessResponse(resp, "验证码发送成功！")
}
