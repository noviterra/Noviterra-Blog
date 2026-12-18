// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"fmt"
	"net/http"

	"Noviterra/server/app/agent/agentapi/internal/logic"
	"Noviterra/server/app/agent/agentapi/internal/svc"
	"Noviterra/server/app/agent/agentapi/internal/types"
	"Noviterra/server/pkg/api/response"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 输入手动知识库内容
func InputBlogDataHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.InputBlogDataRequest
		if err := httpx.Parse(r, &req); err != nil {
			logx.WithContext(r.Context()).Debugw("输入知识库内容：请求解析失败",
				logx.Field("error-type", fmt.Sprintf("%T", err)),
			)
			httpx.ErrorCtx(r.Context(), w, response.InvalidHTTPRequest(err))
			return
		}

		l := logic.NewInputBlogDataLogic(r.Context(), svcCtx)
		resp, err := l.InputBlogData(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.WriteJsonCtx(r.Context(), w, resp.Resp.Status, resp)
		}
	}
}
