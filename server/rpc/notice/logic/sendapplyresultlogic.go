package logic

import (
	"context"

	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/notice/svc"
	"Noviterra/server/rpc/notice/types/noticerpc"
)

type SendApplyResultLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendApplyResultLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendApplyResultLogic {
	return &SendApplyResultLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 发送友链申请进度邮件
func (l *SendApplyResultLogic) SendApplyResult(in *noticerpc.SendApplyResultRequest) (*noticerpc.Response, error) {

	resp := new(noticerpc.Response)
	// 参数校验
	op, err := validate.NewNoticeValidate().ValidateFriendLinkEmailResultInfo(validate.InputValidateFriendLinkResult{
		Email:   in.Email,
		Link:    in.Link,
		Process: in.Process,
	})
	if err != nil {
		return l.svcCtx.NoticeResponse.FailResponseWithErr(resp, err)
	}

	// 用户校验 操作用户与被操作用户是否相同
	id := l.svcCtx.CtxData.GetUserIDFromContext(l.ctx)
	if id == "" {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "信息校验失败！", errcode.InvalidParam, errcode.Failed)
	}

	// 邮箱输入为空的话 找用户注册账号对应的email
	if op.Email == "" {
		op.Email, err = l.svcCtx.IdentityRepository.GetUserEmailByID(l.ctx, id)
		if err != nil {
			// 日志记录
		}
	}

	emailSubject, emailBody := l.svcCtx.EmailSender.TextFriendLinkEmail(op.Link, op.Process)
	if emailSubject == "" || emailBody == "" { // 发送进度的验证码 不应该给前端用户返回err 仅在日志中记录就行
		return l.svcCtx.NoticeResponse.FailResponse(resp, "信息编辑失败！", errcode.InvalidParam, errcode.Failed)
	}
	err = l.svcCtx.EmailSender.SendTextEmails([]string{op.Email}, emailSubject, emailBody)
	if err != nil {
		return l.svcCtx.NoticeResponse.FailResponse(resp, "邮件发送失败！", errcode.InternalError, errcode.Failed)
	}

	return l.svcCtx.NoticeResponse.SuccessResponse(resp, "邮件发送成功！")
}
