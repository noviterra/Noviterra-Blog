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

// 上传文章正文图片
func UploadArticleContentImageHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 先解析 multipart，让普通字段进入 r.Form，httpx.ParseForm 才能读取图片文件名。
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			logx.WithContext(r.Context()).Errorw("上传文章正文图片：表单解析失败",
				logx.Field("error", err),
			)
			writeUploadArticleContentImageError(w, r, "表单解析失败", errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
			return
		}

		var req types.UploadArticleContentImageRequest
		if err := httpx.ParseForm(r, &req); err != nil {
			logx.WithContext(r.Context()).Errorw("上传文章正文图片：参数解析失败",
				logx.Field("error", err),
			)
			writeUploadArticleContentImageError(w, r, "正文图片文件名格式错误", errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
			return
		}

		file, header, err := r.FormFile("image")
		if err != nil {
			logx.WithContext(r.Context()).Errorw("上传文章正文图片：读取图片文件失败",
				logx.Field("filename", req.Filename),
				logx.Field("error", err),
			)
			writeUploadArticleContentImageError(w, r, "请上传正文图片", errcode.InvalidParam, errcode.UploadArticleContentImageFail)
			return
		}
		defer file.Close()

		l := logic.NewUploadArticleContentImageLogic(r.Context(), svcCtx)
		resp, err := l.UploadArticleContentImage(&req, header, file)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

func writeUploadArticleContentImageError(
	w http.ResponseWriter,
	r *http.Request,
	message string,
	status int,
	code int,
) {
	httpx.WriteJsonCtx(r.Context(), w, status, &types.UploadArticleContentImageResponse{
		ContentImage: "",
		Resp: types.Response{
			Status:  status,
			Code:    code,
			Message: message,
		},
	})
}
