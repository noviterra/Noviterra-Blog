// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/app/file/filerpc/types/filerpc"
	"Noviterra/server/app/user/userrpc/types/userrpc"
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strconv"
	"strings"

	"Noviterra/server/app/file/fileapi/internal/svc"
	"Noviterra/server/app/file/fileapi/internal/types"

	"github.com/go-playground/validator/v10"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/wrapperspb"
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
		RemoveImageFile(address, fileName string) error
	}
	uploadUserModel interface {
		GetSelfInfo(ctx context.Context, in *userrpc.GetUserInfoRequest,
			opts ...grpc.CallOption) (*userrpc.UserInfoResponse, error)
		UpdateSelfInfo(ctx context.Context, in *userrpc.UpdateUserInfoRequest,
			opts ...grpc.CallOption) (*userrpc.Response, error)
	}
	uploadArticleModel interface {
		UpdateArticleCover(ctx context.Context, in *articlerpc.UpdateArticleCoverRequest,
			opts ...grpc.CallOption) (*articlerpc.UpdateArticleCoverResponse, error)
	}
	UploadImageLogic struct {
		logx.Logger
		ctx                     context.Context
		ctxdata                 uploadCtxdata
		serviceTokenInterceptor uploadServiceTokenInterceptor
		fileModel               uploadFileModel
		fileValidate            uploadFileValidate
		fileOpeartor            uploadFileOperator
		userModel               uploadUserModel
		articleModel            uploadArticleModel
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
		userModel:               svcCtx.UserModel,
		articleModel:            svcCtx.ArticleModel,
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
			logx.Field("master", req.Master),
		)
		return l.failUploadImageResponse(resp, "用户未登录！", errcode.Unauthorized, errcode.Failed)
	}

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.serviceTokenInterceptor.GetServiceTokenInConf(),
		"user-id", userID,
	)

	// 头像领域 master 必须是当前登录用户自己 防止伪造他人归属
	if req.Field == "avatar" && strings.TrimSpace(req.Master) != userID {
		l.Errorw("上传图片文件：头像归属与登录用户不一致",
			logx.Field("master", req.Master),
		)
		return l.failUploadImageResponse(resp, "仅允许更新当前登录用户自己的头像！",
			errcode.Forbidden, errcode.Failed)
	}

	// 头像领域的归属必须是登录用户本人 防止借他人ID落盘与更新
	if req.Field == "avatar" && req.Master != userID {
		l.Errorw("上传图片文件：头像归属与登录用户不一致",
			logx.Field("master", req.Master),
			logx.Field("user-id", userID),
		)
		return l.failUploadImageResponse(resp, "无权为其他用户更新头像！",
			errcode.Forbidden, errcode.Failed)
	}

	master, err := toAny(req.Master)
	if err != nil {
		l.Errorw("上传图片文件：图片归属值类型转换失败，请联系管理员",
			logx.Field("master", req.Master),
			logx.Field("error", err),
		)
		return l.failUploadImageResponse(resp, err.Error(),
			errcode.InvalidParam, errcode.Failed)
	}
	rep, err := l.fileModel.UploadImage(ctx, &filerpc.UploadImageRequest{
		Field:  req.Field,
		Master: master,
	})
	if err != nil {
		l.Errorw("上传图片文件：RPC 返回业务失败",
			logx.Field("rpc", "UploadImage"),
			logx.Field("field", req.Field),
			logx.Field("master", master),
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
			logx.Field("master", master),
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

	if uErr := l.applyMasterFieldUpdate(ctx, rep.File.Field, rep.File.FileName, userID, req.Master); uErr != nil {
		// 字段更新失败 回滚已保存的文件 保证数据与文件一致
		if rErr := l.fileOpeartor.RemoveImageFile(rep.File.Address, rep.File.FileName); rErr != nil {
			l.Errorw("上传图片文件：字段更新失败后回滚文件失败",
				logx.Field("file-name", rep.File.FileName),
				logx.Field("error", rErr),
			)
		}
		l.Errorw("上传图片文件：图片归属字段更新失败",
			logx.Field("field", rep.File.Field),
			logx.Field("file-name", rep.File.FileName),
			logx.Field("error", uErr),
		)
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

// applyMasterFieldUpdate 图片保存成功后 按领域调用归属服务的字段更新接口
// avatar走userrpc更新头像 cover走articlerpc更新封面 content正文图片名由前端写入正文 无字段更新
func (l *UploadImageLogic) applyMasterFieldUpdate(
	ctx context.Context, field, fileName, userID, master string,
) error {
	switch field {
	case "avatar":
		return l.updateAvatarField(ctx, userID, fileName)
	case "cover":
		return l.updateArticleCoverField(ctx, master, fileName)
	default:
		return nil
	}
}

// updateAvatarField 携带fileName请求用户服务更新头像字段 其余资料字段回填原值保持不变
func (l *UploadImageLogic) updateAvatarField(ctx context.Context, userID, fileName string) error {
	current, err := l.userModel.GetSelfInfo(ctx, &userrpc.GetUserInfoRequest{ID: userID})
	if err != nil || current.GetResp() == nil || current.GetResp().Code != errcode.Success || current.GetData() == nil {
		return errors.New("读取当前用户资料失败！")
	}
	data := current.GetData()
	rep, err := l.userModel.UpdateSelfInfo(ctx, &userrpc.UpdateUserInfoRequest{
		ID:               userID,
		UserName:         data.UserName,
		Avatar:           fileName,
		Age:              data.Age,
		Gender:           data.Gender,
		SelfIntroduction: data.SelfIntroduction,
	})
	if err != nil {
		return err
	}
	if rep == nil || rep.Code != errcode.Success {
		message := "用户服务未返回更新结果！"
		if rep != nil && rep.Message != "" {
			message = rep.Message
		}
		return errors.New(message)
	}
	return nil
}

// updateArticleCoverField 携带fileName请求文章服务更新封面字段 master为发布后拿到的文章雪花ID
func (l *UploadImageLogic) updateArticleCoverField(ctx context.Context, master, fileName string) error {
	articleID, err := strconv.ParseInt(strings.TrimSpace(master), 10, 64)
	if err != nil || articleID <= 0 {
		return fmt.Errorf("封面归属的文章ID无效！")
	}
	rep, err := l.articleModel.UpdateArticleCover(ctx, &articlerpc.UpdateArticleCoverRequest{
		ArticleID: articleID,
		NewCover:  fileName,
	})
	if err != nil {
		return err
	}
	if rep == nil || rep.Resp == nil || rep.Resp.Code != errcode.Success {
		message := "文章服务未返回更新结果！"
		if rep != nil && rep.Resp != nil && rep.Resp.Message != "" {
			message = rep.Resp.Message
		}
		return errors.New(message)
	}
	return nil
}

func toAny(v interface{}) (*anypb.Any, error) {
	if v == nil {
		return nil, nil
	}

	var protoMsg proto.Message
	switch val := v.(type) {
	case string:
		// 将 string 包装为 Protobuf 的 StringValue 消息
		protoMsg = wrapperspb.String(val)
	case int64:
		// 将 int64 包装为 Protobuf 的 Int64Value 消息
		protoMsg = wrapperspb.Int64(val)
	case int:
		// 如果传入的是 int，先转为 int64 再包装
		protoMsg = wrapperspb.Int64(int64(val))
	case nil:
		return nil, nil
	case proto.Message:
		// 如果已经是 Protobuf 消息，直接使用
		protoMsg = val
	default:
		return nil, fmt.Errorf("不支持的类型: %T", v)
	}

	// 2. 使用官方工具将 Protobuf 消息打包成 Any
	return anypb.New(protoMsg)
}
