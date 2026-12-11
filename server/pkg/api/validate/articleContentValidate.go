package validate

import (
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	ArticleContentImageDir         = "articlecontent"
	ArticleContentImageMaxFileSize = 5 << 20
	ArticleContentImageMaxPixels   = 40_000_000
)

var allowedContentImageExt = map[string]struct{}{
	".jpg":  {},
	".jpeg": {},
	".png":  {},
}

var articleContentImageFilenamePattern = regexp.MustCompile(`^content_image\d{13}\.jpg$`)

// SaveArticleContentImage 校验并保存文章正文图片，统一转码为 JPEG。
func (av *ArticleValidate) SaveArticleContentImage(
	header *multipart.FileHeader,
	file multipart.File,
	filename string,
) (string, error) {
	if err := av.ValidateArticleContentImageUpload(header, file); err != nil {
		return "", err
	}
	if err := av.ValidateArticleContentImageFilename(filename); err != nil {
		return "", err
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", errors.New("读取正文图片失败！")
	}
	conf, _, err := image.DecodeConfig(file)
	if err != nil {
		return "", errors.New("不是有效的图片文件！")
	}
	if conf.Width <= 0 ||
		conf.Height <= 0 ||
		int64(conf.Width)*int64(conf.Height) > ArticleContentImageMaxPixels {
		return "", errors.New("正文图片尺寸过大！")
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", errors.New("读取正文图片失败！")
	}
	source, _, err := image.Decode(file)
	if err != nil {
		return "", errors.New("正文图片解析失败！")
	}

	saveDir := filepath.Join("./static", ArticleContentImageDir)
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return "", errors.New("正文图片目录创建失败！")
	}

	savePath := filepath.Join(saveDir, filename)
	tempFile, err := os.CreateTemp(saveDir, ".content_image_*.tmp")
	if err != nil {
		return "", errors.New("正文图片保存失败！")
	}
	tempPath := tempFile.Name()
	defer func() {
		_ = tempFile.Close()
		_ = os.Remove(tempPath)
	}()

	bounds := source.Bounds()
	canvas := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(canvas, canvas.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(canvas, canvas.Bounds(), source, bounds.Min, draw.Over)
	if err := jpeg.Encode(tempFile, canvas, &jpeg.Options{Quality: 90}); err != nil {
		return "", errors.New("正文图片转码失败！")
	}
	if err := tempFile.Sync(); err != nil {
		return "", errors.New("正文图片写入失败！")
	}
	if err := tempFile.Close(); err != nil {
		return "", errors.New("正文图片写入失败！")
	}
	if err := os.Chmod(tempPath, 0644); err != nil {
		return "", errors.New("正文图片权限设置失败！")
	}
	// Windows 下 Rename 不能覆盖已有目标，重试保存同一文件名时先移除旧文件。
	if err := os.Rename(tempPath, savePath); err != nil {
		if removeErr := os.Remove(savePath); removeErr != nil && !os.IsNotExist(removeErr) {
			return "", errors.New("正文图片替换失败！")
		}
		if err := os.Rename(tempPath, savePath); err != nil {
			return "", errors.New("正文图片保存失败！")
		}
	}

	return filename, nil
}

// ValidateArticleContentImageFilename 只接受前端按毫秒时间戳生成的正文图片名。
func (av *ArticleValidate) ValidateArticleContentImageFilename(filename string) error {
	if !articleContentImageFilenamePattern.MatchString(filename) {
		return errors.New("正文图片文件名格式出错！")
	}
	return nil
}

// ValidateArticleContentImageUpload 校验正文图片上传参数，不信任扩展名声明的类型。
func (av *ArticleValidate) ValidateArticleContentImageUpload(
	header *multipart.FileHeader,
	file multipart.File,
) error {
	if header == nil || file == nil {
		return errors.New("未上传有效正文图片！")
	}
	if header.Size <= 0 {
		return errors.New("未上传有效正文图片！")
	}
	if header.Size > ArticleContentImageMaxFileSize {
		return errors.New("正文图片不能超过5MB！")
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if _, ok := allowedContentImageExt[ext]; !ok {
		return errors.New("正文图片仅支持jpg/jpeg/png！")
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return errors.New("读取正文图片失败！")
	}
	buffer := make([]byte, 512)
	count, err := file.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		return errors.New("读取正文图片失败！")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return errors.New("读取正文图片失败！")
	}

	contentType := http.DetectContentType(buffer[:count])
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || (mediaType != "image/jpeg" && mediaType != "image/png") {
		return errors.New("正文图片内容格式不正确！")
	}
	return nil
}
