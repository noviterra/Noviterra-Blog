// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/file/filerpc/types/filerpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"io"
	"mime/multipart"
	"strings"

	"Noviterra/server/app/file/fileapi/internal/svc"
	"Noviterra/server/app/file/fileapi/internal/types"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type (
	uploadCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	uploadServiceTokenInterceptor interface {
		GetServiceTokenInConf() string
	}
	uploadFileModel interface {
		UploadImage(ctx context.Context, in *filerpc.UploadImageRequest,
			opts ...grpc.CallOption) (*filerpc.UploadImageResponse, error)
	}
	uploadFileValidate interface {
		ValidateImageFile(header *multipart.FileHeader,
			file multipart.File, field string) error
	}
	uploadFileOperator interface {
		SaveImageFile(field, address, fileName string,
			file io.Reader) error
	}
	UploadImageLogic struct {
		logx.Logger
		ctx                     context.Context
		ctxdata                 uploadCtxdata
		serviceTokenInterceptor uploadServiceTokenInterceptor
		fileModel               uploadFileModel
		fileValidate            uploadFileValidate
		fileOpeartor            uploadFileOperator
	}
)

func NewUploadImageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadImageLogic {
	return &UploadImageLogic{
		Logger:                  logx.WithContext(ctx),
		ctx:                     ctx,
		ctxdata:                 svcCtx.Ctxdata,
		serviceTokenInterceptor: svcCtx.ServiceTokenInterceptor,
		fileModel:               svcCtx.FileModel,
		fileValidate:            svcCtx.FileValidate,
		fileOpeartor:            svcCtx.FileOperator,
	}
}

func (l *UploadImageLogic) UploadImage(req *types.UploadImageRequest,
	header *multipart.FileHeader, file multipart.File) (resp *types.UploadImageResponse, err error) {
	resp = new(types.UploadImageResponse)

	if vErr := Validate.Struct(*req); vErr != nil {
		if errs, ok := vErr.(validator.ValidationErrors); ok && len(errs) > 0 {
			return l.failUploadImageResponse(resp, TypeName[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
		}
		return l.failUploadImageResponse(resp, vErr.Error(), errcode.InvalidParam, errcode.Failed)
	}

	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		l.Errorw("上传图片文件：用户未登录，身份校验失败",
			logx.Field("field", req.Field),
			logx.Field("operator_id", req.OperatorID),
		)
		return l.failUploadImageResponse(resp, "用户未登录！", errcode.Unauthorized, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", userID,
	)

	// operator_id 仅用于核对请求声明；真实归属始终以登录态用户ID为准
	if strings.TrimSpace(req.OperatorID) != userID {
		l.Errorw("上传图片文件：操作者与登录用户不一致",
			logx.Field("operator_id", req.OperatorID),
			logx.Field("user_id", userID),
		)
		return l.failUploadImageResponse(resp, "仅允许当前登录用户上传图片！",
			errcode.Forbidden, errcode.Failed)
	}

	rep, err := l.fileModel.UploadImage(ctx, &filerpc.UploadImageRequest{
		Field:      req.Field,
		OperatorID: userID,
	})
	if err != nil {
		l.Errorw("上传图片文件：RPC 返回业务失败",
			logx.Field("rpc", "UploadImage"),
			logx.Field("field", req.Field),
			logx.Field("operator_id", req.OperatorID),
			logx.Field("error", err),
		)
		return l.failUploadImageResponse(resp, err.Error(),
			errcode.InvalidParam, errcode.Failed)
	}
	if rep.Resp == nil || rep.Resp.Code != errcode.Success || rep.File == nil {
		message := "系统繁忙，请稍后再试！"
		if rep.Resp != nil && rep.Resp.Message != "" {
			message = rep.Resp.Message
		}
		l.Errorw("上传图片文件：RPC 执行未完成",
			logx.Field("rpc", "UploadImage"),
			logx.Field("field", req.Field),
			logx.Field("operator_id", req.OperatorID),
			logx.Field("message", message),
		)
		return l.failUploadImageResponse(resp, message,
			errcode.InternalError, errcode.Failed)
	}

	// 文件校验 校验失败均为客户端输入问题 直接返回具体原因
	err = l.fileValidate.ValidateImageFile(header, file, rep.File.Field)
	if err != nil {
		l.Errorw("上传图片文件：图片校验失败",
			logx.Field("field", rep.File.Field),
			logx.Field("error", err),
		)
		return l.failUploadImageResponse(resp, err.Error(),
			errcode.InvalidParam, errcode.UploadImageFileFail)
	}

	// 校验通过之后执行保存操作
	err = l.fileOpeartor.SaveImageFile(rep.File.Field, rep.File.Address, rep.File.FileName, file)
	if err != nil {
		return l.failUploadImageResponse(resp, "系统繁忙，图像上传失败！",
			errcode.InternalError, errcode.Failed)
	}

	l.Infow("上传图片文件：文件上传成功！",
		logx.Field("file-name", rep.File.FileName),
	)
	return l.successUploadImageResponse(resp, rep)
}

func (l *UploadImageLogic) failUploadImageResponse(resp *types.UploadImageResponse,
	msg string, status, code int) (*types.UploadImageResponse, error) {
	if resp == nil {
		resp = new(types.UploadImageResponse)
	}
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}

	return resp, nil
}

func (l *UploadImageLogic) successUploadImageResponse(resp *types.UploadImageResponse,
	rep *filerpc.UploadImageResponse) (*types.UploadImageResponse, error) {
	if resp == nil {
		resp = new(types.UploadImageResponse)
	}
	resp.FileName = rep.File.FileName
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "图片上传成功！",
	}

	return resp, nil
}
