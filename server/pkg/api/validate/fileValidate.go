package validate

import (
	"errors"
	"fmt"
	"image"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"regexp"
	"strings"
)

type FileValidate struct {
}

func NewFileValidate() *FileValidate {
	return &FileValidate{}
}

var (
	errFileFieldEmpty       = errors.New("图片领域传入为空！")
	errFileFieldInvalid     = errors.New("图片领域不存在！")
	errUnknownImageFiled    = errors.New("未知的图片场景！")
	errFileHasNoInfo        = errors.New("未上传有效图片文件！")
	errUserUnknownExt       = errors.New("暂不支该图片文件的扩展名！")
	errReadImageFail        = errors.New("图片文件读取失败！")
	errFileInvalid          = errors.New("无效的图片文件！")
	errFileSizeTooBig       = errors.New("文件尺寸过大！")
	errFileExtNoSameContent = errors.New("文件内容与扩展名不符")
)

var imageFilePrefix = map[string]string{
	"avatar":     "avatar_user_",
	"cover":      "article_cover_",
	"content":    "article_content_",
	"comment":    "comment_image_",
	"friendlink": "friendlink_logo_",
	"station":    "station_cover_",
}

func (fv *FileValidate) ValidateField(field string) (string, error) {
	field = strings.TrimSpace(field)
	if field == "" {
		return "", errFileFieldEmpty
	}
	if _, ok := imageFilePrefix[field]; !ok {
		return "", errFileFieldInvalid
	}
	return field, nil
}

func (fv *FileValidate) ImageFileName(field, userID string, timestamp int64) string {
	return fmt.Sprintf("%s%s_time_%d.jpg", imageFilePrefix[field], userID, timestamp)
}

var imageOwnerTime = regexp.MustCompile(`^([A-Za-z0-9_-]{6,10})_time_[1-9][0-9]{12}$`)

// ValidateImageFileName 只接受对应领域的无后缀文件名，返回上传者 ID。
func (fv *FileValidate) ValidateImageFileName(field, name string) (string, error) {
	prefix, ok := imageFilePrefix[field]
	if !ok {
		return "", errFileFieldInvalid
	}
	suffix, found := strings.CutPrefix(name, prefix)
	if !found {
		return "", errors.New("图片文件名与领域不匹配！")
	}
	match := imageOwnerTime.FindStringSubmatch(suffix)
	if match == nil {
		return "", errors.New("图片文件名格式错误！")
	}
	return match[1], nil
}

// 每类领域内的图片文件约束结构体
type imagePolicy struct {
	MaxBytes  int64
	MaxPixels int64
	Exts      map[string]string // 支持的扩展名
}

var exts = map[string]string{".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png"}

// 每类领域内的图片文件约束
var imagePolicies = map[string]imagePolicy{
	"avatar":     {MaxBytes: 6 << 20, MaxPixels: 4000 * 4000, Exts: exts},
	"cover":      {MaxBytes: 16 << 20, MaxPixels: 8000 * 8000, Exts: exts},
	"content":    {MaxBytes: 16 << 20, MaxPixels: 8000 * 8000, Exts: exts},
	"comment":    {MaxBytes: 10 << 20, MaxPixels: 6000 * 6000, Exts: exts},
	"friendlink": {MaxBytes: 8 << 20, MaxPixels: 4000 * 4000, Exts: exts},
	"station":    {MaxBytes: 16 << 20, MaxPixels: 8000 * 8000, Exts: exts},
}

// ValidateImageFile 校验图片类型文件
func (fv *FileValidate) ValidateImageFile(
	header *multipart.FileHeader,
	file multipart.File,
	field string) error {
	policy, ok := imagePolicies[field]
	if !ok {
		return errUnknownImageFiled
	}
	if header == nil || file == nil {
		return errFileHasNoInfo
	}
	// 校验文件大小
	if header.Size <= 0 || header.Size >= policy.MaxBytes {
		return fmt.Errorf("文件大小需要在 1B ~ %dMB 之间！", policy.MaxBytes>>20)
	}
	// 校验扩展名白名单
	ext := strings.ToLower(path.Ext(header.Filename))
	wantMime, ok := policy.Exts[ext]
	if !ok {
		return errUserUnknownExt
	}
	//  魔数嗅探：内容与扩展名必须一致（改名的 exe 过不了这关） 防止篡改文件
	buf := make([]byte, 512)
	n, err := io.ReadFull(file, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return errReadImageFail
	}
	mime := http.DetectContentType(buf[:n])
	if !strings.HasPrefix(mime, wantMime) {
		return errFileExtNoSameContent
	}
	// 真实解码头部校验格式 + 防像素炸弹
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return errReadImageFail
	}
	conf, format, err := image.DecodeConfig(file)
	if err != nil || (format != "jpeg" && format != "png") {
		return errFileInvalid
	}
	if conf.Width <= 0 || conf.Height <= 0 ||
		int64(conf.Width)*int64(conf.Height) > policy.MaxPixels {
		return errFileSizeTooBig
	}
	// 复位游标 交给存储层从头读
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return errReadImageFail
	}

	// 交棒复位
	_, err = file.Seek(0, io.SeekStart)
	return err
}
