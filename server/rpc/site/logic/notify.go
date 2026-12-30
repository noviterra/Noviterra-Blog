package logic

import (
	"context"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/notice/types/noticerpc"
	"Noviterra/server/rpc/site/svc"

	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
)

// 站点写操作已完成。通知失败只落日志，避免重复提交业务数据。
func notify(ctx context.Context, deps *svc.ServiceContext, email, process, link string) bool {
	ctx = metadata.AppendToOutgoingContext(ctx, "service-token", deps.ServiceTokenInterceptor.GetServiceTokenInConf(), "user-id", deps.CtxData.GetUserIDFromContext(ctx))
	var rep *noticerpc.Response
	var err error
	switch process {
	case "Subscribe", "Unsubscribe":
		rep, err = deps.NoticeModel.SendSubscribeStatus(ctx, &noticerpc.SendSubscribeRequest{Email: email, Process: process})
	default:
		rep, err = deps.NoticeModel.SendApplyResult(ctx, &noticerpc.SendApplyResultRequest{Email: email, Process: process, Link: link})
	}
	if err != nil || rep.GetStatus() == 0 || rep.GetCode() != errcode.Success {
		zap.L().Error("发送站点通知失败", zap.String("process", process), zap.Error(err), zap.Int64("code", rep.GetCode()))
		return false
	}
	return true
}
