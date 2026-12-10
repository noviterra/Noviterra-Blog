package logic

import (
	"context"

	"Noviterra/server/app/site/siteapi/internal/types"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type siteContextProvider interface {
	GetUserIDFromContext(ctx context.Context) string
}

type siteTokenProvider interface {
	GetServiceTokenInConf() string
	GetSkipTokenInConf() string
}

func siteRPCContext(
	ctx context.Context,
	ctxdata siteContextProvider,
	token siteTokenProvider,
	protected bool,
) context.Context {
	ctx = metadata.AppendToOutgoingContext(ctx, "service-token", token.GetServiceTokenInConf())
	if protected {
		return metadata.AppendToOutgoingContext(ctx, "user-id", ctxdata.GetUserIDFromContext(ctx))
	}
	return metadata.AppendToOutgoingContext(ctx, "skip-token", token.GetSkipTokenInConf())
}

func siteFailure(message string, status, code int) types.Response {
	return types.Response{
		Status:  status,
		Code:    code,
		Message: message,
	}
}

func mapSiteResponse(
	logger logx.Logger,
	rep *siterpc.Response,
	err error,
	code int,
) types.Response {
	if err != nil || rep.GetStatus() == 0 {
		logger.Errorw("站点 RPC 调用失败或响应不完整",
			logx.Field("code", code),
			logx.Field("grpc-code", status.Code(err).String()),
		)
		return siteFailure("站点服务暂不可用", errcode.InternalError, code)
	}
	return siteFailure(rep.GetMessage(), int(rep.GetStatus()), int(rep.GetCode()))
}

func feedbackDTO(row *siterpc.Feedback) types.Feedback {
	return types.Feedback{
		ID:        row.GetID(),
		ParentID:  row.GetParentID(),
		RootID:    row.GetRootID(),
		Comment:   row.GetComment(),
		Status:    int(row.GetStatus()),
		CreatedAt: row.GetCreatedAt(),
	}
}

func friendLinkAdminDTO(row *siterpc.FriendLinkAdmin) types.FriendLinkAdmin {
	return types.FriendLinkAdmin{
		ID:              row.GetID(),
		Link:            row.GetLink(),
		LinkName:        row.GetLinkName(),
		LinkLogo:        row.GetLinkLogo(),
		SelfInformation: row.GetSelfInformation(),
		Applicant:       row.GetApplicant(),
		Email:           row.GetEmail(),
		Status:          int(row.GetStatus()),
		CreatedAt:       row.GetCreatedAt(),
	}
}
