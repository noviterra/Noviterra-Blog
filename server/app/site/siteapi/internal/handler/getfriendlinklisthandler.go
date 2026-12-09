// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"net/http"

	"Noviterra/server/app/site/siteapi/internal/logic"
	"Noviterra/server/app/site/siteapi/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 读取已审核友链
func GetFriendLinkListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewGetFriendLinkListLogic(r.Context(), svcCtx)
		resp, err := l.GetFriendLinkList()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.WriteJsonCtx(r.Context(), w, resp.Resp.Status, resp)
		}
	}
}
