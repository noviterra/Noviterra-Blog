// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"Noviterra/server/pkg/api/response"
	"net/http"

	"Noviterra/server/app/article/articleapi/internal/logic"
	"Noviterra/server/app/article/articleapi/internal/svc"
	"Noviterra/server/app/article/articleapi/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetArticleDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetArticleDetailRequest
		if err := httpx.ParsePath(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, response.InvalidHTTPRequest(err))
			return
		}

		l := logic.NewGetArticleDetailLogic(r.Context(), svcCtx)
		resp, err := l.GetArticleDetail(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
