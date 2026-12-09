// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"Noviterra/server/pkg/api/response"
	"net/http"

	"Noviterra/server/app/identity/identityapi/internal/logic"
	"Noviterra/server/app/identity/identityapi/internal/svc"
	"Noviterra/server/app/identity/identityapi/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 使用 Bearer Access Token 撤销该账号全部 Refresh Token；已签发的 Access Token 到期失效
func LogoutAllHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LogoutAllRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, response.InvalidHTTPRequest(err))
			return
		}

		l := logic.NewLogoutAllLogic(r.Context(), svcCtx)
		resp, err := l.LogoutAll(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.WriteJsonCtx(r.Context(), w, resp.Status, resp)
		}
	}
}
