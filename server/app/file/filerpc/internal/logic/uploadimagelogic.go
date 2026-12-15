package logic

import (
	"Noviterra/server/pkg/shared/errcode"
	"context"
	"fmt"
	"time"

	"Noviterra/server/app/file/filerpc/internal/svc"
	"Noviterra/server/app/file/filerpc/types/filerpc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/protobuf/types/known/anypb"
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
		ValidateOtherMaster(master string) (string, error)
	}
	uploadIdentityValidate interface {
		ValidateUserID(userID string) (string, error)
	}
	uploadArticleValidate interface {
		ValidateSnowID(id int64) (int64, error)
	}
	uploadTypeConversion interface {
		AnypbToInt64(data *anypb.Any) int64
		AnypbToString(data *anypb.Any) string
		StringConversionInt64(data string) (int64, error)
	}
	UploadImageLogic struct {
		ctx context.Context
		logx.Logger
		ctxdata          uploadCtxdata
		fileResponse     uploadFileResponse
		fileValidate     uploadFileValidate
		identityValidate uploadIdentityValidate
		articleValidate  uploadArticleValidate
		typeConversion   uploadTypeConversion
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
		articleValidate:  svcCtx.ArticleValidate,
		typeConversion:   svcCtx.TypesConversion,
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
	// 头像领域 只允许以当前登录用户自己的ID作为归属 防止伪造他人头像
	if in.Field == "avatar" && l.typeConversion.AnypbToString(in.Master) != userID {
		return l.fileResponse.FailUploadImageResponse(resp, "头像只能归属于当前登录用户！",
			errcode.Forbidden, errcode.Failed)
	}

	// 校验图片所在领域
	field, err := l.fileValidate.ValidateField(in.Field)
	if err != nil {
		return l.fileResponse.FailUploadImageResponseWithErr(resp, err)
	}
	master, err := l.getMaster(field, in.Master)
	if err != nil {
		return l.fileResponse.FailUploadImageResponseWithErr(resp, err)
	}

	// 根据发布领域 决定master的数据类型 确定文件存在的位置和文件名
	fileName, address := l.getImageFileAddress(field, master)
	if fileName == "" || address == "" {
		return l.fileResponse.FailUploadImageResponse(resp, "文件保存失败！",
			errcode.InvalidParam, errcode.Failed)
	}

	return l.fileResponse.SuccessUploadImageResponse(resp, fileName, address, field)
}

func (l *UploadImageLogic) getImageFileAddress(field string, master any) (string, string) {
	if master == nil || field == "" {
		return "", ""
	}
	address, ok := fileParent[field]
	if !ok {
		return "", ""
	}
	var fileName string
	switch field {
	case "avatar":
		fileName = fmt.Sprintf("avatar_%v_time_%v.jpg", master, time.Now().UnixMilli())
	case "cover":
		fileName = fmt.Sprintf("article_%v_cover_time_%v.jpg", master, time.Now().UnixMilli())
	case "content":
		fileName = fmt.Sprintf("content_%v_image_time_%v.jpg", master, time.Now().UnixMilli())
	case "comment":
		fileName = fmt.Sprintf("comment_%v_time_%v.jpg", master, time.Now().UnixMilli())
	case "friendlink":
		fileName = fmt.Sprintf("friend_link_%v_logo_time_%v.jpg", master, time.Now().UnixMilli())
	case "station":
		fileName = fmt.Sprintf("station_cover_time_%v.jpg", time.Now().UnixMilli())
	default:
		fileName = ""
	}

	return fileName, address
}

func (l *UploadImageLogic) getMaster(field string, master *anypb.Any) (any, error) {
	switch field {
	case "avatar":
		return l.identityValidate.ValidateUserID(l.typeConversion.AnypbToString(master))
	case "cover", "content", "comment":
		return l.articleValidate.ValidateSnowID(l.articleMasterID(master))
	case "friendlink", "station":
		return l.fileValidate.ValidateOtherMaster(l.typeConversion.AnypbToString(master))
	default:
		return nil, fmt.Errorf("不存在的发布领域：%s", field)
	}
}

// articleMasterID 文章领域（封面、正文、评论）的master是雪花ID
// 前端表单值经api层打包后是字符串 直接发起RPC调用时也可能是int64包装 这里统一转为int64
func (l *UploadImageLogic) articleMasterID(master *anypb.Any) int64 {
	if id := l.typeConversion.AnypbToInt64(master); id > 0 {
		return id
	}
	id, _ := l.typeConversion.StringConversionInt64(l.typeConversion.AnypbToString(master))
	return id
}

var fileParent = map[string]string{
	"avatar":     "/static/useravatar/",
	"comment":    "/static/commentimage/",
	"cover":      "/static/articlecover/",
	"content":    "/static/articlecontent/",
	"friendlink": "/static/friendlink/",
	"station":    "/static/station",
}
