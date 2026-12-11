// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"
	"errors"
	"mime/multipart"

	"Noviterra/server/app/article/articleapi/internal/svc"
	"Noviterra/server/app/article/articleapi/internal/types"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
)

type uploadArticleContentImageCtxData interface {
	GetUserIDFromContext(ctx context.Context) string
	GetUserRoleFromContext(ctx context.Context) int
}

type uploadArticleContentImageValidate interface {
	ValidateArticleContentImageUpload(header *multipart.FileHeader, file multipart.File) error
	ValidateArticleContentImageFilename(filename string) error
	SaveArticleContentImage(
		header *multipart.FileHeader,
		file multipart.File,
		filename string,
	) (string, error)
}

type UploadArticleContentImageLogic struct {
	logx.Logger
	ctx             context.Context
	articleValidate uploadArticleContentImageValidate
	ctxdata         uploadArticleContentImageCtxData
}

// 上传文章正文图片
func NewUploadArticleContentImageLogic(
	ctx context.Context,
	svcCtx *svc.ServiceContext,
) *UploadArticleContentImageLogic {
	return &UploadArticleContentImageLogic{
		Logger:          logx.WithContext(ctx),
		ctx:             ctx,
		articleValidate: svcCtx.ArticleValidate,
		ctxdata:         svcCtx.CtxData,
	}
}

func (l *UploadArticleContentImageLogic) UploadArticleContentImage(
	req *types.UploadArticleContentImageRequest,
	header *multipart.FileHeader,
	file multipart.File,
) (resp *types.UploadArticleContentImageResponse, err error) {
	resp = new(types.UploadArticleContentImageResponse)

	if err := Validate.Struct(*req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			l.Errorw("上传文章正文图片：参数校验失败",
				logx.Field("field", errs[0].Field()),
				logx.Field("rule", errs[0].Tag()),
			)
			return l.failUploadArticleContentImageResponse(
				resp,
				TypeName[errs[0].Field()]+"格式错误！",
				errcode.InvalidParam,
				errcode.UploadArticleContentImageFail,
			)
		}
		l.Errorw("上传文章正文图片：参数校验失败",
			logx.Field("error", err),
		)
		return l.failUploadArticleContentImageResponse(
			resp,
			"正文图片上传失败",
			errcode.InvalidParam,
			errcode.UploadArticleContentImageFail,
		)
	}

	publisherID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if publisherID == "" {
		l.Errorw("上传文章正文图片：身份校验失败",
			logx.Field("filename", req.Filename),
		)
		return l.failUploadArticleContentImageResponse(
			resp,
			"用户ID为空！",
			errcode.Unauthorized,
			errcode.GetUserInfoFail,
		)
	}

	role := l.ctxdata.GetUserRoleFromContext(l.ctx)
	if role < 1 {
		l.Errorw("上传文章正文图片：操作权限不足",
			logx.Field("filename", req.Filename),
			logx.Field("publisher-id", publisherID),
			logx.Field("publisher-role", role),
		)
		return l.failUploadArticleContentImageResponse(
			resp,
			"用户身份权限不足！",
			errcode.Forbidden,
			errcode.ArticleOperationOutOfBounds,
		)
	}

	if err := l.articleValidate.ValidateArticleContentImageFilename(req.Filename); err != nil {
		l.Errorw("上传文章正文图片：文件名校验失败",
			logx.Field("filename", req.Filename),
			logx.Field("publisher-id", publisherID),
			logx.Field("error", err),
		)
		return l.failUploadArticleContentImageResponse(
			resp,
			err.Error(),
			errcode.InvalidParam,
			errcode.UploadArticleContentImageFail,
		)
	}
	if err := l.articleValidate.ValidateArticleContentImageUpload(header, file); err != nil {
		l.Errorw("上传文章正文图片：文件校验失败",
			logx.Field("filename", req.Filename),
			logx.Field("publisher-id", publisherID),
			logx.Field("error", err),
		)
		return l.failUploadArticleContentImageResponse(
			resp,
			err.Error(),
			errcode.InvalidParam,
			errcode.UploadArticleContentImageFail,
		)
	}

	contentImage, err := l.articleValidate.SaveArticleContentImage(header, file, req.Filename)
	if err != nil {
		l.Errorw("上传文章正文图片：保存图片失败",
			logx.Field("filename", req.Filename),
			logx.Field("publisher-id", publisherID),
			logx.Field("error", err),
		)
		return l.failUploadArticleContentImageResponse(
			resp,
			err.Error(),
			errcode.InternalError,
			errcode.UploadArticleContentImageFail,
		)
	}
	if contentImage == "" {
		l.Errorw("上传文章正文图片：保存结果文件名为空",
			logx.Field("filename", req.Filename),
			logx.Field("publisher-id", publisherID),
		)
		return l.failUploadArticleContentImageResponse(
			resp,
			"正文图片保存失败",
			errcode.InternalError,
			errcode.UploadArticleContentImageFail,
		)
	}

	l.Infow("上传文章正文图片成功",
		logx.Field("publisher-id", publisherID),
		logx.Field("publisher-role", role),
		logx.Field("content-image", contentImage),
	)
	resp.ContentImage = contentImage
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "正文图片上传成功！",
	}

	return resp, nil
}

func (l *UploadArticleContentImageLogic) failUploadArticleContentImageResponse(
	resp *types.UploadArticleContentImageResponse,
	message string,
	status int,
	code int,
) (*types.UploadArticleContentImageResponse, error) {
	resp.ContentImage = ""
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: message,
	}
	return resp, nil
}
