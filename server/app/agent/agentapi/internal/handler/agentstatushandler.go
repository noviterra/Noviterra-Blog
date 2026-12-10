// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"net/http"

	"Noviterra/server/app/agent/agentapi/internal/logic"
	"Noviterra/server/app/agent/agentapi/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取站点助手状态
func AgentStatusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewAgentStatusLogic(r.Context(), svcCtx)
		resp, err := l.AgentStatus()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.WriteJsonCtx(r.Context(), w, resp.Resp.Status, resp)
		}
	}
}
