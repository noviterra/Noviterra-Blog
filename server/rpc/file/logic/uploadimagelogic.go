package logic

import (
	"bytes"
	"context"
	"strings"
	"sync/atomic"
	"time"

	"Noviterra/server/domain/validate"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/file/svc"
	"Noviterra/server/rpc/file/types/filerpc"

	"go.uber.org/zap"
)

type UploadImageLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadImageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadImageLogic {
	return &UploadImageLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UploadImage 校验归属与图片内容，写入成功才返回文件名。
func (l *UploadImageLogic) UploadImage(in *filerpc.UploadImageRequest) (*filerpc.UploadImageResponse, error) {
	resp := new(filerpc.UploadImageResponse)

	userID := l.svcCtx.Ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		return l.svcCtx.FileResponse.FailUploadImageResponse(resp, "用户未登录！",
			errcode.Unauthorized, errcode.Failed)
	}

	operatorID := strings.TrimSpace(in.OperatorID)
	if operatorID != userID {
		return l.svcCtx.FileResponse.FailUploadImageResponse(resp, "操作者与当前登录用户不一致！",
			errcode.Forbidden, errcode.Failed)
	}

	// 校验图片所在领域
	field, err := validate.NewFileValidate().ValidateField(in.Field)
	if err != nil {
		return l.svcCtx.FileResponse.FailUploadImageResponseWithErr(resp, err)
	}
	operatorID, err = validate.NewIdentityValidate().ValidateUserID(operatorID)
	if err != nil {
		return l.svcCtx.FileResponse.FailUploadImageResponseWithErr(resp, err)
	}

	// 文件位置由领域决定，文件名由后端生成，不依赖文章等业务记录ID
	fileName, address := l.getImageFileAddress(field, operatorID)
	if fileName == "" || address == "" {
		return l.svcCtx.FileResponse.FailUploadImageResponse(resp, "文件保存失败！",
			errcode.InvalidParam, errcode.Failed)
	}

	file := bytes.NewReader(in.GetContent())
	if err := validate.NewFileValidate().ValidateImageFile(in.GetOriginalName(), file.Size(), file, field); err != nil {
		return l.svcCtx.FileResponse.FailUploadImageResponse(resp, err.Error(), errcode.InvalidParam, errcode.UploadImageFileFail)
	}
	if err := l.svcCtx.FileOperator.SaveImageFile(field, address, fileName, file); err != nil {
		l.Error("保存图片失败", zap.Error(err))
		return l.svcCtx.FileResponse.FailUploadImageResponse(resp, "系统繁忙，图像上传失败！", errcode.InternalError, errcode.Failed)
	}
	return l.svcCtx.FileResponse.SuccessUploadImageResponse(resp, fileName, address, field)
}

func (l *UploadImageLogic) getImageFileAddress(field string, operatorID string) (string, string) {
	if operatorID == "" || field == "" {
		return "", ""
	}
	address, ok := fileParent[field]
	if !ok {
		return "", ""
	}
	return validate.NewFileValidate().ImageFileName(field, operatorID, nextImageTimestamp()), address
}

var lastImageTimestamp atomic.Int64

// nextImageTimestamp 在同一文件RPC进程内生成严格递增的毫秒值，避免同毫秒并发上传重名。
func nextImageTimestamp() int64 {
	now := time.Now().UnixMilli()
	for {
		previous := lastImageTimestamp.Load()
		next := now
		if next <= previous {
			next = previous + 1
		}
		if lastImageTimestamp.CompareAndSwap(previous, next) {
			return next
		}
	}
}

var fileParent = map[string]string{
	"avatar":     "/static/useravatar/",
	"comment":    "/static/commentimage/",
	"cover":      "/static/articlecover/",
	"content":    "/static/articlecontent/",
	"friendlink": "/static/friendlink/",
	"station":    "/static/station",
}
