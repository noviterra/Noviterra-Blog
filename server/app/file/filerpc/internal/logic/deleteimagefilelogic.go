package logic

import (
	"context"
	"errors"
	"os"

	"Noviterra/server/app/file/filerpc/internal/svc"
	"Noviterra/server/app/file/filerpc/types/filerpc"
	"Noviterra/server/pkg/api/validate"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteImageFileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteImageFileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteImageFileLogic {
	return &DeleteImageFileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DeleteImageFile 删除当前登录用户上传的图片
func (l *DeleteImageFileLogic) DeleteImageFile(in *filerpc.DeleteImageFileRequest) (*filerpc.Response, error) {
	userID := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	logger := l.WithFields(logx.Field("user_id", userID), logx.Field("field", in.GetField()),
		logx.Field("image_file_name", in.GetImageFileName()))
	if id, err := validate.NewIdentityValidate().ValidateUserID(userID); err != nil || id != userID {
		logger.Errorw("删除图片文件：登录身份无效", logx.Field("error", err))
		return l.svcCtx.FileResponse.FailResponse("登录身份无效！", errcode.Unauthorized, errcode.Failed)
	}
	role, err := l.svcCtx.IdentityRepository.GetUserRole(l.ctx, userID)
	if err != nil {
		logger.Errorw("删除图片文件：查询用户权限失败", logx.Field("error", err))
		return l.svcCtx.FileResponse.FailResponse("查询用户权限失败！", errcode.InternalError, errcode.GetUserInfoFail)
	}
	logger = logger.WithFields(logx.Field("role", role))
	if role < 1 {
		logger.Error("删除图片文件：权限不足")
		return l.svcCtx.FileResponse.FailResponse("用户身份权限不足！", errcode.Forbidden, errcode.Failed)
	}

	fileValidate := validate.NewFileValidate()
	field, err := fileValidate.ValidateField(in.GetField())
	if err != nil || field != in.GetField() {
		logger.Errorw("删除图片文件：领域校验失败", logx.Field("error", err))
		return l.svcCtx.FileResponse.FailResponse("图片领域无效！", errcode.InvalidParam, errcode.Failed)
	}
	ownerID, err := fileValidate.ValidateImageFileName(field, in.GetImageFileName())
	if err != nil {
		logger.Errorw("删除图片文件：文件名校验失败", logx.Field("error", err))
		return l.svcCtx.FileResponse.FailResponse(err.Error(), errcode.InvalidParam, errcode.Failed)
	}
	if ownerID != userID {
		logger.Errorw("删除图片文件：图片归属不匹配", logx.Field("owner_id", ownerID))
		return l.svcCtx.FileResponse.FailResponse("仅允许删除自己上传的图片！", errcode.Forbidden, errcode.Failed)
	}

	address := fileParent[field]
	if address == "" {
		logger.Error("删除图片文件：未配置图片存储路径")
		return l.svcCtx.FileResponse.FailResponse("图片删除失败！", errcode.InternalError, errcode.DeleteImageFileFail)
	}
	logger = logger.WithFields(logx.Field("address", address))
	if err := l.svcCtx.FileOperator.DeleteImageFile(address, in.ImageFileName+".jpg"); err != nil {
		logger.Errorw("删除图片文件失败", logx.Field("error", err))
		if errors.Is(err, os.ErrNotExist) {
			return l.svcCtx.FileResponse.FailResponse("图片文件不存在！", errcode.NotFound, errcode.DeleteImageFileFail)
		}
		return l.svcCtx.FileResponse.FailResponse("图片删除失败！", errcode.InternalError, errcode.DeleteImageFileFail)
	}
	logger.Info("删除图片文件成功")
	return l.svcCtx.FileResponse.SuccessResponse("图片删除成功！")
}
