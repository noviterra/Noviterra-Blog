package logic

import (
	"context"
	"strings"

	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/notice/svc"
	"Noviterra/server/rpc/notice/types/noticerpc"

	"go.uber.org/zap"
)

type SendSubscribeStatusLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendSubscribeStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendSubscribeStatusLogic {
	return &SendSubscribeStatusLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 发送订阅状态邮件
func (l *SendSubscribeStatusLogic) SendSubscribeStatus(in *noticerpc.SendSubscribeRequest) (*noticerpc.Response, error) {
	resp := new(noticerpc.Response)

	email, err := validate.NewNoticeValidate().ValidateFriendEmail(in.Email)
	if err != nil {
		l.Error("发送订阅状态邮件：邮箱校验失败",
			zap.Any("error", err),
		)
		return l.svcCtx.NoticeResponse.FailResponseWithErr(resp, err)
	}

	process := strings.TrimSpace(in.Process)
	if process != "Subscribe" && process != "Unsubscribe" {
		l.Error("发送订阅状态邮件：处理类型不合法",
			zap.Any("process", process),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "信息领域不合法！",
			errcode.InvalidParam, errcode.Failed)
	}

	subject, object := l.svcCtx.EmailSender.TextSubscribeTemplate(process)
	if subject == "" || object == "" {
		l.Error("发送订阅状态邮件：邮件模板内容为空",
			zap.Any("process", process),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "发布信息为空！",
			errcode.InvalidParam, errcode.Failed)
	}

	err = l.svcCtx.EmailSender.SendTextEmails([]string{email}, subject, object)
	if err != nil {
		l.Error("发送订阅状态邮件失败",
			zap.Any("process", process),
			zap.Any("error", err),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "信息发送失败！",
			errcode.InternalError, errcode.Failed)
	}

	l.Info("发送订阅状态邮件成功",
		zap.Any("process", process),
	)
	return l.svcCtx.NoticeResponse.SuccessResponse(resp, "订阅信息发送成功！")
}
