// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"net"
	"net/http"

	"Noviterra/server/app/user/userapi/internal/logic"
	"Noviterra/server/app/user/userapi/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func getUserInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewGetUserInfoLogic(r.Context(), svcCtx)
		resp, err := l.GetUserInfo(profileClientIP(r))
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

// 站点 Nginx 会覆盖 X-Real-IP。直连公网请求只取连接地址。
func profileClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer := net.ParseIP(host)
	if peer.IsPrivate() || peer.IsLoopback() {
		if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
			host = realIP
		}
	}
	// 本地开发通过回环地址访问，交给高德定位当前主机。
	if net.ParseIP(host).IsLoopback() {
		return ""
	}
	return host
}
