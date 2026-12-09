// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"net/http"

	"Noviterra/server/app/article/articleapi/internal/logic"
	"Noviterra/server/app/article/articleapi/internal/svc"
	"Noviterra/server/app/article/articleapi/internal/types"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func PublishArticleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 先解析multipart 普通字段进入r.Form，后续httpx.Parse才能读到
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			logx.WithContext(r.Context()).Debugw("发布文章：表单解析失败",
				logx.Field("code", errcode.ValidateArticleRequestParamFail),
			)
			httpx.WriteJsonCtx(r.Context(), w, errcode.InvalidParam, &types.PublishArticleResponse{
				Response: types.Response{
					Status:  errcode.InvalidParam,
					Code:    errcode.ValidateArticleRequestParamFail,
					Message: "表单解析失败",
				},
			})
			return
		}

		var req types.PublishArticleRequest
		if err := httpx.ParseForm(r, &req); err != nil {
			logx.WithContext(r.Context()).Debugw("发布文章：表单参数无效",
				logx.Field("code", errcode.ValidateArticleRequestParamFail),
			)
			httpx.WriteJsonCtx(r.Context(), w, errcode.InvalidParam, &types.PublishArticleResponse{
				Response: types.Response{
					Status:  errcode.InvalidParam,
					Code:    errcode.ValidateArticleRequestParamFail,
					Message: "表单参数无效",
				},
			})
			return
		}

		// 获取上传的文件
		file, header, err := r.FormFile("cover")
		if err != nil {
			logx.WithContext(r.Context()).Debugw("发布文章：请上传封面图片",
				logx.Field("code", errcode.ValidateArticleCoverFail),
			)
			httpx.WriteJsonCtx(r.Context(), w, errcode.InvalidParam, &types.PublishArticleResponse{
				Response: types.Response{
					Status:  errcode.InvalidParam,
					Code:    errcode.ValidateArticleCoverFail,
					Message: "请上传封面图片",
				},
			})
			return
		}
		defer file.Close()

		l := logic.NewPublishArticleLogic(r.Context(), svcCtx)
		resp, err := l.PublishArticle(&req, header, file)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.WriteJsonCtx(r.Context(), w, resp.Status, resp)
		}
	}
}
