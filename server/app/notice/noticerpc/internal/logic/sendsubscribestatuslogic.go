package logic

import (
	"context"
	"strings"

	"Noviterra/server/app/notice/noticerpc/internal/svc"
	"Noviterra/server/app/notice/noticerpc/types/noticerpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendSubscribeStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendSubscribeStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendSubscribeStatusLogic {
	return &SendSubscribeStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 发送订阅状态邮件
func (l *SendSubscribeStatusLogic) SendSubscribeStatus(in *noticerpc.SendSubscribeRequest) (*noticerpc.Response, error) {
	resp := new(noticerpc.Response)

	email, err := validate.NewNoticeValidate().ValidateFriendEmail(in.Email)
	if err != nil {
		l.Errorw("发送订阅状态邮件：邮箱校验失败",
			logx.Field("error", err),
		)
		return l.svcCtx.NoticeResponse.FailResponseWithErr(resp, err)
	}

	process := strings.TrimSpace(in.Process)
	if process != "Subscribe" && process != "Unsubscribe" {
		l.Errorw("发送订阅状态邮件：处理类型不合法",
			logx.Field("process", process),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "信息领域不合法！",
			errcode.InvalidParam, errcode.Failed)
	}

	subject, object := l.svcCtx.EmailSender.TextSubscribeTemplate(process)
	if subject == "" || object == "" {
		l.Errorw("发送订阅状态邮件：邮件模板内容为空",
			logx.Field("process", process),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "发布信息为空！",
			errcode.InvalidParam, errcode.Failed)
	}

	err = l.svcCtx.EmailSender.SendTextEmails([]string{email}, subject, object)
	if err != nil {
		l.Errorw("发送订阅状态邮件失败",
			logx.Field("process", process),
			logx.Field("error", err),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "信息发送失败！",
			errcode.InternalError, errcode.Failed)
	}

	l.Infow("发送订阅状态邮件成功",
		logx.Field("process", process),
	)
	return l.svcCtx.NoticeResponse.SuccessResponse(resp, "订阅信息发送成功！")
}
