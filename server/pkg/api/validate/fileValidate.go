package validate

import (
	"errors"
	"fmt"
	"image"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"strings"
	"unicode/utf8"
)

type FileValidate struct {
}

func NewFileValidate() *FileValidate {
	return &FileValidate{}
}

const (
	maxMasterLength = 100
)

var (
	errFileFieldEmpty       = errors.New("图片上传领域传入为空！")
	errFileFieldInvalid     = errors.New("图片上传领域不存在！")
	errOtherMasterEmpty     = errors.New("图片名不能为空！")
	errOtherMasterTooLong   = errors.New("图片名超出了字数限制！")
	errUnknownImageFiled    = errors.New("未知的图片场景！")
	errFileHasNoInfo        = errors.New("未上传有效图片文件！")
	errUserUnknownExt       = errors.New("暂不支该图片文件的扩展名！")
	errReadImageFail        = errors.New("图片文件读取失败！")
	errFileInvalid          = errors.New("无效的图片文件！")
	errFileSizeTooBig       = errors.New("文件尺寸过大！")
	errFileExtNoSameContent = errors.New("文件内容与扩展名不符")
)

var fileField = map[string]struct{}{
	"avatar": {}, "content": {}, "comment": {}, "cover": {},
	"friendlink": {}, "station": {},
}

func (fv *FileValidate) ValidateField(field string) (string, error) {
	field = strings.TrimSpace(field)
	if field == "" {
		return "", errFileFieldEmpty
	}
	if _, ok := fileField[field]; !ok {
		return "", errFileFieldInvalid
	}
	return field, nil
}

// ValidateOtherMaster 校验非唯一、非格式化的数据
// 对于具体属于user、article的文件，其都有id作为唯一标识
// 对于没有依赖性的 如友链的logo、站点的封面等，传来的只能是一个普通的字符串 因此这里就进行简单的限制
func (fv *FileValidate) ValidateOtherMaster(master string) (string, error) {
	master = strings.TrimSpace(master)
	if master == "" {
		return "", errOtherMasterEmpty
	}
	if utf8.RuneCountInString(master) > maxMasterLength {
		return "", errOtherMasterTooLong
	}
	// 该值会直接拼进文件名 只保留字母数字与-_ 其余字符替换为下划线
	master = sanitizeFriendLinkName(master)
	if master == "" {
		return "", errOtherMasterEmpty
	}
	return master, nil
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
