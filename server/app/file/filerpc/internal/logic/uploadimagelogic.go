package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"Noviterra/server/app/file/filerpc/internal/svc"
	"Noviterra/server/app/file/filerpc/types/filerpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	uploadCtxdata interface {
		GetUserIDFromContext(ctx context.Context) string
	}
	uploadFileResponse interface {
		FailUploadImageResponse(resp *filerpc.UploadImageResponse,
			msg string, status int32, code int64) (*filerpc.UploadImageResponse, error)
		FailUploadImageResponseWithErr(resp *filerpc.UploadImageResponse,
			err error) (*filerpc.UploadImageResponse, error)
		SuccessUploadImageResponse(resp *filerpc.UploadImageResponse,
			fileName, address, field string) (*filerpc.UploadImageResponse, error)
	}
	uploadFileValidate interface {
		ValidateField(field string) (string, error)
	}
	uploadIdentityValidate interface {
		ValidateUserID(userID string) (string, error)
	}
	UploadImageLogic struct {
		ctx context.Context
		logx.Logger
		ctxdata          uploadCtxdata
		fileResponse     uploadFileResponse
		fileValidate     uploadFileValidate
		identityValidate uploadIdentityValidate
	}
)

func NewUploadImageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadImageLogic {
	return &UploadImageLogic{
		ctx:              ctx,
		Logger:           logx.WithContext(ctx),
		ctxdata:          svcCtx.Ctxdata,
		fileResponse:     svcCtx.FileResponse,
		fileValidate:     svcCtx.FileValidate,
		identityValidate: svcCtx.IdentityValidate,
	}
}

// UploadImage 主要是校验api层传入的领域与图片归属 存储逻辑在pkg/api/validate中 最终由api层进行调用
func (l *UploadImageLogic) UploadImage(in *filerpc.UploadImageRequest) (*filerpc.UploadImageResponse, error) {
	resp := new(filerpc.UploadImageResponse)

	userID := l.ctxdata.GetUserIDFromContext(l.ctx)
	if userID == "" {
		return l.fileResponse.FailUploadImageResponse(resp, "用户未登录！",
			errcode.Unauthorized, errcode.Failed)
	}

	operatorID := strings.TrimSpace(in.OperatorID)
	if operatorID != userID {
		return l.fileResponse.FailUploadImageResponse(resp, "操作者与当前登录用户不一致！",
			errcode.Forbidden, errcode.Failed)
	}

	// 校验图片所在领域
	field, err := l.fileValidate.ValidateField(in.Field)
	if err != nil {
		return l.fileResponse.FailUploadImageResponseWithErr(resp, err)
	}
	operatorID, err = l.identityValidate.ValidateUserID(operatorID)
	if err != nil {
		return l.fileResponse.FailUploadImageResponseWithErr(resp, err)
	}

	// 文件位置由领域决定，文件名由后端生成，不依赖文章等业务记录ID
	fileName, address := l.getImageFileAddress(field, operatorID)
	if fileName == "" || address == "" {
		return l.fileResponse.FailUploadImageResponse(resp, "文件保存失败！",
			errcode.InvalidParam, errcode.Failed)
	}

	return l.fileResponse.SuccessUploadImageResponse(resp, fileName, address, field)
}

func (l *UploadImageLogic) getImageFileAddress(field string, operatorID string) (string, string) {
	if operatorID == "" || field == "" {
		return "", ""
	}
	address, ok := fileParent[field]
	if !ok {
		return "", ""
	}
	timestamp := nextImageTimestamp()
	var fileName string
	switch field {
	case "avatar":
		fileName = fmt.Sprintf("avatar_user_%s_time_%d.jpg", operatorID, timestamp)
	case "cover":
		fileName = fmt.Sprintf("article_cover_%s_time_%d.jpg", operatorID, timestamp)
	case "content":
		fileName = fmt.Sprintf("article_content_%s_time_%d.jpg", operatorID, timestamp)
	case "comment":
		fileName = fmt.Sprintf("comment_image_%s_time_%d.jpg", operatorID, timestamp)
	case "friendlink":
		fileName = fmt.Sprintf("friendlink_logo_%s_time_%d.jpg", operatorID, timestamp)
	case "station":
		fileName = fmt.Sprintf("station_cover_%s_time_%d.jpg", operatorID, timestamp)
	default:
		fileName = ""
	}

	return fileName, address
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
