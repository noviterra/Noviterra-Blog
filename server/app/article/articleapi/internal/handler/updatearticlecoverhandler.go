// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"Noviterra/server/pkg/api/response"
	"net/http"

	"Noviterra/server/app/article/articleapi/internal/logic"
	"Noviterra/server/app/article/articleapi/internal/svc"
	"Noviterra/server/app/article/articleapi/internal/types"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func UpdateArticleCoverHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 先解析 multipart，让普通字段进入 r.Form，httpx.Parse 才能读取 article_id
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			httpx.WriteJsonCtx(r.Context(), w, errcode.InvalidParam, &types.UpdateArticleCoverResponse{
				Cover: "",
				Resp: types.Response{
					Status:  errcode.InvalidParam,
					Code:    errcode.ValidateArticleRequestParamFail,
					Message: "表单解析失败",
				},
			})
			return
		}

		var req types.UpdateArticleCoverRequest
		if err := httpx.ParseForm(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, response.InvalidHTTPRequest(err))
			return
		}

		// 获取上传的文件
		file, header, err := r.FormFile("cover")
		if err != nil {
			httpx.WriteJsonCtx(r.Context(), w, errcode.InvalidParam, &types.UpdateArticleCoverResponse{
				Cover: "",
				Resp: types.Response{
					Status:  errcode.InvalidParam,
					Code:    errcode.ValidateArticleCoverFail,
					Message: "请上传图片",
				},
			})
			return
		}
		defer file.Close()

		l := logic.NewUpdateArticleCoverLogic(r.Context(), svcCtx)
		resp, err := l.UpdateArticleCover(&req, header, file)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
