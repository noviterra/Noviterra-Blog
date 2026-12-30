package api

import (
	"io"
	"net/http"
	"strings"

	types "Noviterra/server/api/dto/file"
	"Noviterra/server/api/response"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/file/types/filerpc"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

const uploadRequestBodyLimit = 20 << 20

type FileAPI struct {
	Base
	Client filerpc.FileServiceClient
}

func (f *FileAPI) DeleteImageFile(c *gin.Context) {
	req := new(types.DeleteImageFileRequest)
	if err := c.ShouldBind(req); err != nil {
		f.Error("删除图片文件：参数解析失败", zap.Any("error", err))

		response.Code(c, "删除图片参数格式错误！", errcode.InvalidParam, errcode.Failed)
		return
	}

	userID := f.CtxData.GetUserIDFromContext(c.Request.Context())
	role := f.CtxData.GetUserRoleFromContext(c.Request.Context())
	logger := f.With(zap.Any("user_id", userID), zap.Any("role", role))
	if err := check.Struct(req); err != nil {
		logger.Error("删除图片文件：参数校验失败", zap.Any("error", err))

		response.Code(c, "图片领域或文件名格式错误！", errcode.InvalidParam, errcode.Failed)
		return
	}

	logger = logger.With(zap.Any("field", req.Field), zap.Any("image_file_name", req.ImageFileName))
	if userID == "" {
		logger.Error("删除图片文件：用户未登录")

		response.Code(c, "用户未登录！", errcode.Unauthorized, errcode.Failed)
		return
	}

	if role < 1 {
		logger.Error("删除图片文件：权限不足")

		response.Code(c, "用户身份权限不足！", errcode.Forbidden, errcode.Failed)
		return
	}

	ctx := f.userContext(c, userID)

	rep, err := f.Client.DeleteImageFile(ctx, &filerpc.DeleteImageFileRequest{
		Field:         req.Field,
		ImageFileName: req.ImageFileName,
	})
	if err != nil || rep == nil {
		logger.Error("删除图片文件：RPC 调用失败", zap.Any("error", err))

		response.Code(c, "图片删除失败！", errcode.InternalError, errcode.DeleteImageFileFail)
		return
	}

	if rep.Code != errcode.Success {
		logger.Error("删除图片文件：RPC 返回业务失败",
			zap.Any("status", rep.Status),
			zap.Any("code", rep.Code),
			zap.Any("message", rep.Message),
		)
	} else {
		logger.Info("删除图片文件成功")
	}

	response.Code(c, rep.Message, int(rep.Status), int(rep.Code))
}

func (f *FileAPI) UploadImage(c *gin.Context) {
	r := c.Request

	// 文件业务上限为 16MB，请求体预留 multipart 开销后由具体场景继续校验
	r.Body = http.MaxBytesReader(c.Writer, r.Body, uploadRequestBodyLimit)

	// 先解析multipart：普通字进r.Form 文件进r.MultipartForm
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		f.Error("上传图片文件：参数解析失败",
			zap.Any("error", err),
		)

		response.FailUploadImage(c, err.Error(), errcode.InvalidParam, errcode.UploadImageFileFail)
		return
	}

	defer r.MultipartForm.RemoveAll() // 清理临时文件防磁盘泄露

	req := new(types.UploadImageRequest)
	if err := c.ShouldBind(req); err != nil {
		f.Error("上传图片文件：参数解析失败",
			zap.Any("error", err),
		)

		response.FailUploadImage(c, err.Error(), errcode.InvalidParam, errcode.UploadImageFileFail)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		f.Error("上传图片文件：读取图片文件失败",
			zap.Any("field", req.Field),
			zap.Any("operator_id", req.OperatorID),
			zap.Any("error", err),
		)

		response.FailUploadImage(c, "请上传图片文件！", errcode.InvalidParam, errcode.ReadImageFileFail)
		return
	}

	defer file.Close()

	if vErr := check.Struct(req); vErr != nil {
		if errs, ok := vErr.(validator.ValidationErrors); ok && len(errs) > 0 {
			response.FailUploadImage(c, fileFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		response.FailUploadImage(c, vErr.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	userID := f.CtxData.GetUserIDFromContext(c.Request.Context())
	if userID == "" {
		f.Error("上传图片文件：用户未登录，身份校验失败",
			zap.Any("field", req.Field),
			zap.Any("operator_id", req.OperatorID),
		)

		response.FailUploadImage(c, "用户未登录！", errcode.Unauthorized, errcode.Failed)
		return
	}

	ctx := f.userContext(c, userID)

	// operator_id 仅用于核对请求声明；真实归属始终以登录态用户ID为准
	if strings.TrimSpace(req.OperatorID) != userID {
		f.Error("上传图片文件：操作者与登录用户不一致",
			zap.Any("operator_id", req.OperatorID),
			zap.Any("user_id", userID),
		)

		response.FailUploadImage(c, "仅允许当前登录用户上传图片！", errcode.Forbidden, errcode.Failed)
		return
	}

	content, err := io.ReadAll(io.LimitReader(file, 16<<20))
	if err != nil {
		response.FailUploadImage(c, "读取图片失败", errcode.InvalidParam, errcode.ReadImageFileFail)
		return
	}

	rep, err := f.Client.UploadImage(ctx, &filerpc.UploadImageRequest{
		OriginalName: header.Filename,
		Content:      content,
		Field:        req.Field,
		OperatorID:   userID,
	})
	if err != nil {
		f.Error("上传图片文件：RPC 返回业务失败",
			zap.Any("rpc", "UploadImage"),
			zap.Any("field", req.Field),
			zap.Any("operator_id", req.OperatorID),
			zap.Any("error", err),
		)

		response.FailUploadImage(c, err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.GetResp() == nil {
		response.FailUploadImage(c, "系统繁忙，请稍后再试！", errcode.InternalError, errcode.Failed)
		return
	}

	if rep.Resp.Code != errcode.Success {
		response.FailUploadImage(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	if rep.File == nil {
		response.FailUploadImage(c, "图片上传失败！", errcode.InternalError, errcode.Failed)
		return
	}

	f.Info("上传图片文件：文件上传成功！",
		zap.Any("file-name", rep.File.FileName),
	)

	response.UploadImage(c, rep)
}
