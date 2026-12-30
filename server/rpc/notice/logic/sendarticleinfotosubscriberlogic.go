package logic

import (
	"context"
	"fmt"
	"strings"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/notice/svc"
	"Noviterra/server/rpc/notice/types/noticerpc"

	"go.uber.org/zap"
)

type SendArticleInfoToSubscriberLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendArticleInfoToSubscriberLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendArticleInfoToSubscriberLogic {
	return &SendArticleInfoToSubscriberLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 给订阅者发布文章更新邮件
func (l *SendArticleInfoToSubscriberLogic) SendArticleInfoToSubscriber(in *noticerpc.SendArticleInfoToSubscribeRequest) (*noticerpc.Response, error) {
	resp := new(noticerpc.Response)
	if in == nil {
		l.Error("发布文章通知：请求参数为空")
		return l.svcCtx.NoticeResponse.FailResponse(resp, "文章信息不能为空！",
			errcode.InvalidParam, errcode.Failed)
	}

	title := strings.TrimSpace(in.GetTitle())
	information := strings.TrimSpace(in.GetInformation())
	if title == "" || information == "" {
		l.Error("发布文章通知：标题或简介为空")
		return l.svcCtx.NoticeResponse.FailResponse(resp, "文章标题和简介不能为空！",
			errcode.InvalidParam, errcode.Failed)
	}

	emails, err := l.svcCtx.SiteRepository.ListSubscriptionEmails(l.ctx)
	if err != nil {
		l.Error("发布文章通知：读取订阅邮箱失败",
			zap.Any("error", err),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "读取订阅邮箱失败！",
			errcode.InternalError, errcode.Failed)
	}
	if len(emails) == 0 {
		l.Info("发布文章通知：当前没有订阅用户",
			zap.Any("title", title),
		)
		return l.svcCtx.NoticeResponse.SuccessResponse(resp, "暂无可发送的订阅邮箱！")
	}

	subject, body := l.svcCtx.EmailSender.TextPublishArticleTemplate(title, information)
	if subject == "" || body == "" {
		l.Error("发布文章通知：邮件模板内容为空",
			zap.Any("title", title),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "文章通知模板生成失败！",
			errcode.InternalError, errcode.Failed)
	}

	if err := l.svcCtx.EmailSender.SendTextEmails(emails, subject, body); err != nil {
		l.Error("发布文章通知：批量发送邮件失败",
			zap.Any("title", title),
			zap.Any("recipient-count", len(emails)),
			zap.Any("error", err),
		)
		return l.svcCtx.NoticeResponse.FailResponse(resp, "文章通知邮件发送失败！",
			errcode.InternalError, errcode.Failed)
	}

	l.Info("发布文章通知邮件发送成功",
		zap.Any("title", title),
		zap.Any("recipient-count", len(emails)),
	)
	return l.svcCtx.NoticeResponse.SuccessResponse(resp,
		fmt.Sprintf("文章更新通知已发送给%d位订阅者！", len(emails)))
}
