// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"net/http"

	"Noviterra/server/app/site/siteapi/internal/logic"
	"Noviterra/server/app/site/siteapi/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetFriendLinkAdminListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewGetFriendLinkAdminListLogic(r.Context(), svcCtx)
		resp, err := l.GetFriendLinkAdminList()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
