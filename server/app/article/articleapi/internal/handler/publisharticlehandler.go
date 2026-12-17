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
		// 封面不再随发布请求上传 发布成功后由前端携带article_id调用file服务上传
		var req types.PublishArticleRequest
		if err := httpx.ParseForm(r, &req); err != nil {
			logx.WithContext(r.Context()).Debugw("发布文章：参数无效",
				logx.Field("code", errcode.ValidateArticleRequestParamFail),
			)
			httpx.WriteJsonCtx(r.Context(), w, errcode.InvalidParam, &types.PublishArticleResponse{
				Response: types.Response{
					Status:  errcode.InvalidParam,
					Code:    errcode.ValidateArticleRequestParamFail,
					Message: "参数无效：" + err.Error(),
				},
			})
			return
		}

		l := logic.NewPublishArticleLogic(r.Context(), svcCtx)
		resp, err := l.PublishArticle(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.WriteJsonCtx(r.Context(), w, resp.Status, resp)
		}
	}
}
