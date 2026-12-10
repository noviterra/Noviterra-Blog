package logic

import (
	"context"
	"mime/multipart"
	"strings"

	"Noviterra/server/app/user/userapi/internal/svc"
	"Noviterra/server/app/user/userapi/internal/types"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type (
	updateAvatarCtxData interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	updateAvatarServiceToken interface {
		GetServiceTokenInConf() string
	}
	updateAvatarUserModel interface {
		GetSelfInfo(ctx context.Context, in *userrpc.GetUserInfoRequest,
			opts ...grpc.CallOption) (*userrpc.UserInfoResponse, error)
		UpdateSelfInfo(ctx context.Context, in *userrpc.UpdateUserInfoRequest,
			opts ...grpc.CallOption) (*userrpc.Response, error)
	}
	updateAvatarStorage interface {
		SaveAvatarImage(header *multipart.FileHeader, file multipart.File,
			userID string) (string, error)
		RemoveAvatarImage(userID, filename string) error
	}
)

type UpdateUserAvatarLogic struct {
	logx.Logger
	ctx           context.Context
	ctxdata       updateAvatarCtxData
	serviceToken  updateAvatarServiceToken
	userModel     updateAvatarUserModel
	avatarStorage updateAvatarStorage
}

func NewUpdateUserAvatarLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserAvatarLogic {
	return &UpdateUserAvatarLogic{
		Logger:        logx.WithContext(ctx),
		ctx:           ctx,
		ctxdata:       svcCtx.CtxData,
		serviceToken:  svcCtx.ServiceTokenInterceptor,
		userModel:     svcCtx.UserModel,
		avatarStorage: svcCtx.UserAvatarValidate,
	}
}

func (l *UpdateUserAvatarLogic) UpdateUserAvatar(
	header *multipart.FileHeader,
	file multipart.File,
) (*types.UpdateUserAvatarResponse, error) {
	resp := new(types.UpdateUserAvatarResponse)
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Errorw("更新个人头像：身份校验失败")
		return l.failAvatarResponse(resp, "未登录，身份验证失败！",
			errcode.Unauthorized, errcode.Failed)
	}

	filename, err := l.avatarStorage.SaveAvatarImage(header, file, userID)
	if err != nil {
		l.Errorw("更新个人头像：保存头像文件失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		return l.failAvatarResponse(resp, err.Error(), errcode.InvalidParam, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceToken.GetServiceTokenInConf(),
		"user-id", userID,
	)
	cleanupNewAvatar := func() {
		if err := l.avatarStorage.RemoveAvatarImage(userID, filename); err != nil {
			l.Errorw("更新个人头像：清理失败文件失败",
				logx.Field("user-id", userID),
				logx.Field("avatar", filename),
				logx.Field("error", err),
			)
		}
	}

	current, err := l.userModel.GetSelfInfo(ctx, &userrpc.GetUserInfoRequest{ID: userID})
	if err != nil || current.GetResp() == nil || current.GetResp().GetCode() != errcode.Success ||
		current.GetData() == nil {
		l.Errorw("更新个人头像：读取当前资料失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
		)
		cleanupNewAvatar()
		return l.failAvatarResponse(resp, "读取当前资料失败，请稍后重试",
			errcode.BadGateway, errcode.Failed)
	}

	data := current.GetData()
	updateResp, err := l.userModel.UpdateSelfInfo(ctx, &userrpc.UpdateUserInfoRequest{
		ID:               userID,
		UserName:         data.GetUserName(),
		Avatar:           filename,
		Age:              data.GetAge(),
		Gender:           data.GetGender(),
		SelfIntroduction: data.GetSelfIntroduction(),
	})
	if err != nil || updateResp.GetCode() != errcode.Success {
		l.Errorw("更新个人头像：写入用户资料失败",
			logx.Field("user-id", userID),
			logx.Field("error", err),
			logx.Field("code", updateResp.GetCode()),
			logx.Field("status", updateResp.GetStatus()),
		)
		cleanupNewAvatar()
		return l.failAvatarResponse(resp, "头像更新失败，请稍后重试",
			errcode.BadGateway, errcode.Failed)
	}

	oldAvatar := strings.TrimSpace(data.GetAvatar())
	if oldAvatar != "" && oldAvatar != filename {
		if err := l.avatarStorage.RemoveAvatarImage(userID, oldAvatar); err != nil {
			l.Errorw("更新个人头像：清理旧头像失败",
				logx.Field("user-id", userID),
				logx.Field("avatar", oldAvatar),
				logx.Field("error", err),
			)
		}
	}

	resp.Avatar = "/static/useravatar/" + filename
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "头像更新成功！",
	}
	l.Infow("更新个人头像成功",
		logx.Field("user-id", userID),
		logx.Field("avatar", filename),
	)
	return resp, nil
}

func (l *UpdateUserAvatarLogic) failAvatarResponse(
	resp *types.UpdateUserAvatarResponse,
	message string,
	status, code int,
) (*types.UpdateUserAvatarResponse, error) {
	resp.Avatar = ""
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: message,
	}
	return resp, nil
}
