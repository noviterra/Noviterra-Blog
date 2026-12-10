// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/shared/errcode"
	"net/http"

	"Noviterra/server/app/site/siteapi/internal/logic"
	"Noviterra/server/app/site/siteapi/internal/svc"
	"Noviterra/server/app/site/siteapi/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 友链申请
func ApplyFriendLinkHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			logx.WithContext(r.Context()).Debugw("申请友链：表单解析失败",
				logx.Field("code", errcode.SiteFriendLinkInvalid),
			)
			httpx.ErrorCtx(r.Context(), w, response.InvalidHTTPRequest(err))
			return
		}
		var req types.FriendLinkRequest
		if err := httpx.ParseForm(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, response.InvalidHTTPRequest(err))
			return
		}
		file, header, err := r.FormFile("logo")
		if err != nil {
			httpx.ErrorCtx(
				r.Context(),
				w,
				response.InvalidHTTPRequest(err),
			)
			return
		}
		defer file.Close()

		l := logic.NewApplyFriendLinkLogic(r.Context(), svcCtx)
		resp, err := l.ApplyFriendLink(&req, header, file)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
