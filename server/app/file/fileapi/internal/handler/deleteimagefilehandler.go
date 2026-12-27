// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"Noviterra/server/pkg/shared/errcode"
	"net/http"

	"Noviterra/server/app/file/fileapi/internal/logic"
	"Noviterra/server/app/file/fileapi/internal/svc"
	"Noviterra/server/app/file/fileapi/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func DeleteImageFileHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DeleteImageFileRequest
		if err := httpx.Parse(r, &req); err != nil {
			logx.WithContext(r.Context()).Errorw("删除图片文件：参数解析失败", logx.Field("error", err))
			httpx.WriteJsonCtx(r.Context(), w, errcode.InvalidParam, &types.Response{
				Status: errcode.InvalidParam, Code: errcode.Failed, Message: "删除图片参数格式错误！",
			})
			return
		}

		l := logic.NewDeleteImageFileLogic(r.Context(), svcCtx)
		resp, err := l.DeleteImageFile(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.WriteJsonCtx(r.Context(), w, resp.Status, resp)
		}
	}
}
