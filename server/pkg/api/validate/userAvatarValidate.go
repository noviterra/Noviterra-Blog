package validate

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	avatarDir       = "useravatar"
	avatarMaxSide   = 4096
	avatarJPEGLevel = 88
)

// UserAvatarValidate 负责头像的真实图片校验、JPEG 规范化和文件生命周期。
type UserAvatarValidate struct{}

func NewUserAvatarValidate() *UserAvatarValidate {
	return &UserAvatarValidate{}
}

// ValidateAvatarUpload 校验头像上传参数和真实图片格式。
func (av *UserAvatarValidate) ValidateAvatarUpload(
	header *multipart.FileHeader,
	file multipart.File,
) error {
	if header == nil || file == nil {
		return errors.New("请上传头像图片")
	}
	if header.Size <= 0 {
		return errors.New("头像文件为空")
	}
	if header.Size > int64(MaxFileSize) {
		return errors.New("头像文件不能超过 5MB")
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return errors.New("头像仅支持 JPG、JPEG 或 PNG")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("读取头像文件失败：%w", err)
	}
	config, format, err := image.DecodeConfig(file)
	if err != nil {
		return errors.New("上传内容不是有效图片")
	}
	if format != "jpeg" && format != "png" {
		return errors.New("头像仅支持 JPG、JPEG 或 PNG")
	}
	if config.Width <= 0 || config.Height <= 0 ||
		config.Width > avatarMaxSide || config.Height > avatarMaxSide {
		return fmt.Errorf("头像宽高不能超过 %d 像素", avatarMaxSide)
	}
	_, _ = file.Seek(0, io.SeekStart)
	return nil
}

// SaveAvatarImage 将上传图片规范化为 JPEG，并返回只包含文件名的数据库值。
func (av *UserAvatarValidate) SaveAvatarImage(
	header *multipart.FileHeader,
	file multipart.File,
	userID string,
) (string, error) {
	if err := av.ValidateAvatarUpload(header, file); err != nil {
		return "", err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("读取头像文件失败：%w", err)
	}
	src, _, err := image.Decode(file)
	if err != nil {
		return "", errors.New("上传内容不是有效图片")
	}

	canvas := image.NewRGBA(src.Bounds())
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{
		C: color.White,
	}, image.Point{}, draw.Src)
	draw.Draw(canvas, canvas.Bounds(), src, src.Bounds().Min, draw.Over)

	dir := filepath.Join(".", "static", avatarDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("创建头像目录失败：%w", err)
	}

	safeUserID := strings.NewReplacer("/", "_", "\\", "_", "..", "_", ":", "_").Replace(userID)
	filename := fmt.Sprintf("avatar%stime%d.jpg", safeUserID, time.Now().UnixMilli())
	finalPath := filepath.Join(dir, filename)

	tmp, err := os.CreateTemp(dir, ".avatar-*.tmp")
	if err != nil {
		return "", fmt.Errorf("创建头像临时文件失败：%w", err)
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	// CreateTemp 默认权限为 0600 且 Rename 会保留该权限 静态服务侧读取会 403 这里放开为 0644
	if err := tmp.Chmod(0644); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("设置头像文件权限失败：%w", err)
	}

	if err := jpeg.Encode(tmp, canvas, &jpeg.Options{Quality: avatarJPEGLevel}); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("保存头像失败：%w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("关闭头像文件失败：%w", err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return "", fmt.Errorf("提交头像文件失败：%w", err)
	}
	return filename, nil
}

// RemoveAvatarImage 只允许删除指定用户名下的头像，避免路径穿越或误删其他文件。
func (av *UserAvatarValidate) RemoveAvatarImage(userID, filename string) error {
	filename = strings.TrimSpace(filename)
	if filename == "" {
		return nil
	}
	if filepath.Base(filename) != filename || !strings.HasSuffix(strings.ToLower(filename), ".jpg") {
		return errors.New("头像文件名无效")
	}
	safeUserID := strings.NewReplacer("/", "_", "\\", "_", "..", "_", ":", "_").Replace(userID)
	if !strings.HasPrefix(filename, "avatar"+safeUserID+"time") {
		return errors.New("头像文件不属于当前用户")
	}
	path := filepath.Join(".", "static", avatarDir, filename)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("删除头像文件失败：%w", err)
	}
	return nil
}
