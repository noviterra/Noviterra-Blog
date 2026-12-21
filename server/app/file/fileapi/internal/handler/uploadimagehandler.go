// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package handler

import (
	"Noviterra/server/pkg/shared/errcode"
	"net/http"

	"Noviterra/server/app/file/fileapi/internal/logic"
	"Noviterra/server/app/file/fileapi/internal/svc"
	"Noviterra/server/app/file/fileapi/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

const uploadRequestBodyLimit = 20 << 20

func UploadImageHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 文件业务上限为 16MB，请求体预留 multipart 开销后由具体场景继续校验
		r.Body = http.MaxBytesReader(w, r.Body, uploadRequestBodyLimit)

		// 先解析multipart：普通字进r.Form 文件进r.MultipartForm
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			logx.WithContext(r.Context()).Errorw("上传文图片文件：参数解析失败",
				logx.Field("error", err),
			)
			writeUploadImageResponse(w, r, "", err.Error(),
				errcode.InvalidParam, errcode.UploadImageFileFail)
			return
		}
		defer r.MultipartForm.RemoveAll() // 清理临时文件防磁盘泄露

		// 其他普通字段必须ParseForm 不可以Parse：Parse 的 JsonBody 阶段对 multipart 必报 field is not set
		var req types.UploadImageRequest
		if err := httpx.ParseForm(r, &req); err != nil {
			logx.WithContext(r.Context()).Errorw("上传图片文件：参数解析失败",
				logx.Field("error", err),
			)
			writeUploadImageResponse(w, r, "", err.Error(),
				errcode.InvalidParam, errcode.UploadImageFileFail)
			return
		}

		file, header, err := r.FormFile("image")
		if err != nil {
			logx.WithContext(r.Context()).Errorw("上传图片文件：读取图片文件失败",
				logx.Field("field", req.Field),
				logx.Field("operator_id", req.OperatorID),
				logx.Field("error", err),
			)
			writeUploadImageResponse(w, r, "", "请上传图片文件！",
				errcode.InvalidParam, errcode.ReadImageFileFail)
			return
		}
		defer file.Close()

		l := logic.NewUploadImageLogic(r.Context(), svcCtx)
		resp, err := l.UploadImage(&req, header, file)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			writeUploadImageResponse(w, r, resp.FileName, resp.Resp.Message,
				resp.Resp.Status, resp.Resp.Code)
		}
	}
}

func writeUploadImageResponse(
	w http.ResponseWriter,
	r *http.Request,
	fileName string,
	message string,
	status int,
	code int,
) {
	httpx.WriteJsonCtx(r.Context(), w, status, &types.UploadImageResponse{
		FileName: fileName,
		Resp: types.Response{
			Status:  status,
			Code:    code,
			Message: message,
		},
	})
}
