// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"fmt"
	"net/http"

	"Noviterra/server/app/agent/agentapi/internal/logic"
	"Noviterra/server/app/agent/agentapi/internal/svc"
	"Noviterra/server/app/agent/agentapi/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 建立知识库索引
func SyncKnowledgeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SyncKnowledgeRequest
		if err := httpx.Parse(r, &req); err != nil {
			logx.WithContext(r.Context()).Debugw("同步知识库：请求解析失败",
				logx.Field("error-type", fmt.Sprintf("%T", err)),
			)
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewSyncKnowledgeLogic(r.Context(), svcCtx)
		resp, err := l.SyncKnowledge(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
