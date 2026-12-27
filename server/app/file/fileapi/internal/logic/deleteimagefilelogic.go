// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"Noviterra/server/app/file/fileapi/internal/svc"
	"Noviterra/server/app/file/fileapi/internal/types"
	"Noviterra/server/app/file/filerpc/types/filerpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type deleteImageCtxData interface {
	GetUserIDFromContext(context.Context) string
	GetUserRoleFromContext(context.Context) int
}

type deleteImageFileModel interface {
	DeleteImageFile(context.Context, *filerpc.DeleteImageFileRequest, ...grpc.CallOption) (*filerpc.Response, error)
}

type DeleteImageFileLogic struct {
	logx.Logger
	ctx                     context.Context
	ctxdata                 deleteImageCtxData
	serviceTokenInterceptor uploadServiceTokenInterceptor
	fileModel               deleteImageFileModel
}

func NewDeleteImageFileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteImageFileLogic {
	return &DeleteImageFileLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		ctxdata:                 svcCtx.Ctxdata,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		fileModel:               svcCtx.FileModel,
	}
}

func (l *DeleteImageFileLogic) DeleteImageFile(req *types.DeleteImageFileRequest) (resp *types.Response, err error) {
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	logger := l.WithFields(logx.Field("user_id", userID), logx.Field("role", role))
	if err := Validate.Struct(req); err != nil {
		logger.Errorw("删除图片文件：参数校验失败", logx.Field("error", err))
		return &types.Response{Status: errcode.InvalidParam, Code: errcode.Failed, Message: "图片领域或文件名格式错误！"}, nil
	}
	logger = logger.WithFields(logx.Field("field", req.Field), logx.Field("image_file_name", req.ImageFileName))
	if userID == "" {
		logger.Error("删除图片文件：用户未登录")
		return &types.Response{Status: errcode.Unauthorized, Code: errcode.Failed, Message: "用户未登录！"}, nil
	}
	if role < 1 {
		logger.Error("删除图片文件：权限不足")
		return &types.Response{Status: errcode.Forbidden, Code: errcode.Failed, Message: "用户身份权限不足！"}, nil
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", userID,
	)
	rep, err := l.fileModel.DeleteImageFile(ctx, &filerpc.DeleteImageFileRequest{
		Field: req.Field, ImageFileName: req.ImageFileName,
	})
	if err != nil || rep == nil {
		logger.Errorw("删除图片文件：RPC 调用失败", logx.Field("error", err))
		return &types.Response{Status: errcode.InternalError, Code: errcode.DeleteImageFileFail, Message: "图片删除失败！"}, nil
	}
	if rep.Code != errcode.Success {
		logger.Errorw("删除图片文件：RPC 返回业务失败",
			logx.Field("status", rep.Status), logx.Field("code", rep.Code), logx.Field("message", rep.Message))
	} else {
		logger.Info("删除图片文件成功")
	}
	return &types.Response{Status: int(rep.Status), Code: int(rep.Code), Message: rep.Message}, nil
}
