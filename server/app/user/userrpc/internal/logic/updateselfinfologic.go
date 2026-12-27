package logic

import (
	"context"

	"Noviterra/server/app/model"
	"Noviterra/server/app/user/userrpc/internal/svc"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateSelfInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateSelfInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateSelfInfoLogic {
	return &UpdateSelfInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateSelfInfoLogic) UpdateSelfInfo(in *userrpc.UpdateUserInfoRequest) (*userrpc.Response, error) {
	resp := new(userrpc.Response)

	id := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	if id == "" {
		l.Errorw("上下文获取操作用户ID失败")
		return l.svcCtx.UserResponse.FailResponse(resp, "身份校验失败！",
			errcode.Unauthorized, errcode.GetContextUserIDFail)
	}

	// 参数校验
	identityValidate := validate.NewIdentityValidate()
	userID, err := identityValidate.ValidateUserID(in.ID)
	if err != nil {
		l.Errorw("校验用户ID参数失败",
			logx.Field("validate", in.ID),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "信息校验失败！",
			errcode.InvalidParam, errcode.ValidateUserInfoFail)
	}
	if id != userID {
		l.Errorw("请求发起者ID与被操作ID不同",
			logx.Field("user-id||operator-id", []string{id, userID}),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "信息校验失败！",
			errcode.Forbidden, errcode.UserOperationOutOfBounds)
	}

	validateInput := &validate.InputValidateUserInfo{
		Age:              int(in.Age),
		Name:             in.UserName,
		Gender:           int(in.Gender),
		SelfIntroduction: in.SelfIntroduction,
	}
	userValidate := validate.NewUserValidate(identityValidate)
	// nil 跳过更新，非 nil 的空切片会由 GORM 写入 JSON 数组 []。
	if in.ClearSelfLink || len(in.SelfLink) > 0 {
		validateInput.SelfLink = make([]model.SelfLink, 0, len(in.SelfLink))
		for _, item := range in.SelfLink {
			validateInput.SelfLink = append(validateInput.SelfLink, model.SelfLink{
				LinkName: item.GetLinkName(), Link: item.GetLink(),
			})
		}
	}
	userInfo, err := userValidate.ValidateUserInfo(validateInput)
	if err != nil {
		l.Errorw("校验InputValidateUserInfo参数失败",
			logx.Field("user-info", []string{userID}),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "服务失败："+err.Error(),
			errcode.InvalidParam, errcode.ValidateUserRequestParamFail)
	}

	// 校验用户ID是否存在
	idExist, err := l.svcCtx.IdentityRepository.CheckIDExists(l.ctx, userID)
	if err != nil {
		l.Errorw("数据库操作失败：校验用户ID是否存在失败",
			logx.Field("user-info", []string{userID}),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.GetUserInfoFail)
	}
	if !idExist {
		l.Errorw("用户账号不存在",
			logx.Field("user-info", []string{userID}),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "用户账号不存在！",
			errcode.NotFound, errcode.UserNotFound)
	}

	// 更新用户数据
	err = l.svcCtx.UserRepository.UpdateUsersInfo(model.UserInfo{
		ID:               userID,
		Name:             userInfo.Name,
		Age:              userInfo.Age,
		Gender:           userInfo.Gender,
		Avatar:           in.Avatar,
		SelfIntroduction: userInfo.SelfIntroduction,
		SelfLink:         userInfo.SelfLink,
	})
	if err != nil {
		l.Errorw("数据库操作失败：用户信息更新失败",
			logx.Field("user-info", []string{userID}),
			logx.Field("error", err),
		)
		return l.svcCtx.UserResponse.FailResponse(resp, "系统繁忙，请稍后再试！",
			errcode.InternalError, errcode.UpdateUserInfoFail)
	}

	// 删除缓存
	err = l.svcCtx.UserCache.DelUserInfo(l.ctx, userID)
	if err != nil {
		l.Errorw("缓存操作失败：删除用户缓存信息失败",
			logx.Field("user-info", []string{userID}),
			logx.Field("error", err),
		)
	}

	l.Infow("用户信息更新成功",
		logx.Field("user-info", []string{userID}),
	)
	return l.svcCtx.UserResponse.SuccessResponse(resp, "用户信息更新成功！")
}
