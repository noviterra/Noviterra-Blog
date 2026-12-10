package handler

import (
	"net/http"

	"Noviterra/server/app/user/userapi/internal/logic"
	"Noviterra/server/app/user/userapi/internal/svc"
	"Noviterra/server/app/user/userapi/internal/types"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func updateUserAvatarHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
		if err := r.ParseMultipartForm(6 << 20); err != nil {
			logx.WithContext(r.Context()).Debugw("更新个人头像：表单解析失败",
				logx.Field("code", errcode.ValidateUserRequestParamFail),
			)
			httpx.WriteJsonCtx(r.Context(), w, errcode.InvalidParam, &types.UpdateUserAvatarResponse{
				Resp: types.Response{
					Status:  errcode.InvalidParam,
					Code:    errcode.ValidateUserRequestParamFail,
					Message: "头像表单解析失败",
				},
			})
			return
		}

		file, header, err := r.FormFile("avatar")
		if err != nil {
			httpx.WriteJsonCtx(r.Context(), w, errcode.InvalidParam, &types.UpdateUserAvatarResponse{
				Resp: types.Response{
					Status:  errcode.InvalidParam,
					Code:    errcode.ValidateUserRequestParamFail,
					Message: "请上传头像图片",
				},
			})
			return
		}
		defer file.Close()

		l := logic.NewUpdateUserAvatarLogic(r.Context(), svcCtx)
		resp, err := l.UpdateUserAvatar(header, file)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.WriteJsonCtx(r.Context(), w, resp.Resp.Status, resp)
	}
}
