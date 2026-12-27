package logic

import (
	"context"
	"errors"
	"os"

	"Noviterra/server/app/file/filerpc/internal/svc"
	"Noviterra/server/app/file/filerpc/types/filerpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	deleteImageFileValidate interface {
		ValidateField(field string) (string, error)
		ValidateImageFileName(field, name string) (string, error)
	}
	deleteImageIdentityRepository interface {
		GetUserRole(ctx context.Context, id string) (int, error)
	}
	deleteImageFileOperator interface {
		DeleteImageFile(address, fileName string) error
	}
	deleteImageFileResponse interface {
		FailResponse(msg string, status int32, code int64) (*filerpc.Response, error)
		SuccessResponse(msg string) (*filerpc.Response, error)
	}
	DeleteImageFileLogic struct {
		logx.Logger
		ctx                context.Context
		ctxdata            uploadCtxdata
		identityValidate   uploadIdentityValidate
		identityRepository deleteImageIdentityRepository
		fileValidate       deleteImageFileValidate
		fileOperator       deleteImageFileOperator
		fileResponse       deleteImageFileResponse
	}
)

func NewDeleteImageFileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteImageFileLogic {
	return &DeleteImageFileLogic{
		ctx:                ctx,
		Logger:             logx.WithContext(ctx),
		ctxdata:            svcCtx.Ctxdata,
		identityValidate:   svcCtx.IdentityValidate,
		identityRepository: svcCtx.IdentityRepository,
		fileValidate:       svcCtx.FileValidate,
		fileOperator:       svcCtx.FileOperator,
		fileResponse:       svcCtx.FileResponse,
	}
}

// DeleteImageFile 删除当前登录用户上传的图片
func (l *DeleteImageFileLogic) DeleteImageFile(in *filerpc.DeleteImageFileRequest) (*filerpc.Response, error) {
	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	logger := l.WithFields(logx.Field("user_id", userID), logx.Field("field", in.GetField()),
		logx.Field("image_file_name", in.GetImageFileName()))
	if id, err := l.identityValidate.ValidateUserID(userID); err != nil || id != userID {
		logger.Errorw("删除图片文件：登录身份无效", logx.Field("error", err))
		return l.fileResponse.FailResponse("登录身份无效！", errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.identityRepository.GetUserRole(l.ctx, userID)
	if err != nil {
		logger.Errorw("删除图片文件：查询用户权限失败", logx.Field("error", err))
		return l.fileResponse.FailResponse("查询用户权限失败！", errcode.InternalError, errcode.GetUserInfoFail)
	}
	logger = logger.WithFields(logx.Field("role", role))
	if role < 1 {
		logger.Error("删除图片文件：权限不足")
		return l.fileResponse.FailResponse("用户身份权限不足！", errcode.Forbidden, errcode.Failed)
	}

	field, err := l.fileValidate.ValidateField(in.GetField())
	if err != nil || field != in.GetField() {
		logger.Errorw("删除图片文件：领域校验失败", logx.Field("error", err))
		return l.fileResponse.FailResponse("图片领域无效！", errcode.InvalidParam, errcode.Failed)
	}
	ownerID, err := l.fileValidate.ValidateImageFileName(field, in.GetImageFileName())
	if err != nil {
		logger.Errorw("删除图片文件：文件名校验失败", logx.Field("error", err))
		return l.fileResponse.FailResponse(err.Error(), errcode.InvalidParam, errcode.Failed)
	}
	if ownerID != userID {
		logger.Errorw("删除图片文件：图片归属不匹配", logx.Field("owner_id", ownerID))
		return l.fileResponse.FailResponse("仅允许删除自己上传的图片！", errcode.Forbidden, errcode.Failed)
	}

	address := fileParent[field]
	if address == "" {
		logger.Error("删除图片文件：未配置图片存储路径")
		return l.fileResponse.FailResponse("图片删除失败！", errcode.InternalError, errcode.DeleteImageFileFail)
	}
	logger = logger.WithFields(logx.Field("address", address))
	if err := l.fileOperator.DeleteImageFile(address, in.ImageFileName+".jpg"); err != nil {
		logger.Errorw("删除图片文件失败", logx.Field("error", err))
		if errors.Is(err, os.ErrNotExist) {
			return l.fileResponse.FailResponse("图片文件不存在！", errcode.NotFound, errcode.DeleteImageFileFail)
		}
		return l.fileResponse.FailResponse("图片删除失败！", errcode.InternalError, errcode.DeleteImageFileFail)
	}
	logger.Info("删除图片文件成功")
	return l.fileResponse.SuccessResponse("图片删除成功！")
}
