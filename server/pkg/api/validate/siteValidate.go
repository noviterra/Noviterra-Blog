package validate

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type SiteValidate struct {
}

func NewSiteValidate() *SiteValidate {
	return &SiteValidate{}
}

const (
	MaxLinkLength          = 255
	MaxLinkNameLength      = 20
	MaxInformationLength   = 100
	MaxNoticeTitleLength   = 20
	MaxNoticeMessageLength = 200

	friendLinkLogoDir     = "friendlink"
	friendLinkLogoQuality = 90
	friendLinkLogoMaxSide = 4096
)

var (
	ErrLinkEmpty          = errors.New("链接输入为空！")
	ErrLinkTooLong        = errors.New("链接长度超出了限制！")
	ErrLinkInvalidContent = errors.New("链接内容包含非法字符！")

	ErrLinkNameEmpty          = errors.New("网页名称输入为空！")
	ErrLinkNameTooLong        = errors.New("网页名称长度超出限制！")
	ErrLinkNameInvalidContent = errors.New("网页名称包含非法字符！")

	ErrInformationEmpty          = errors.New("网站简介输入为空！")
	ErrInformationTooLong        = errors.New("网站简介长度超出了限制！")
	ErrInformationInvalidContent = errors.New("网站简介包含非法字符！")
)

type InputValidateFriendLink struct {
	Link        string
	LinkName    string
	Information string
	LinkLogo    string
}
type OutputValidateFriendLink struct {
	Link        string
	LinkName    string
	Information string
	LinkLogo    string
}

// SavedFriendLinkLogo 描述尚未提交到最终文件名的友链 Logo。
type SavedFriendLinkLogo struct {
	BaseName string
	TempName string
}

func (sv *SiteValidate) ValidateFriendLinkInfo(in InputValidateFriendLink) (OutputValidateFriendLink, error) {
	link, err := sv.ValidateLink(in.Link)
	if err != nil {
		return OutputValidateFriendLink{}, err
	}

	linkName, err := sv.ValidateLinkName(in.LinkName)
	if err != nil {
		return OutputValidateFriendLink{}, err
	}

	information, err := sv.ValidateInformation(in.Information)
	if err != nil {
		return OutputValidateFriendLink{}, err
	}

	logo := strings.TrimSpace(in.LinkLogo)
	if logo == "" || utf8.RuneCountInString(logo) > MaxLinkLength || strings.ContainsAny(logo, `/\`) {
		return OutputValidateFriendLink{}, errors.New("Logo 标识无效")
	}

	return OutputValidateFriendLink{
		Link:        link,
		LinkName:    linkName,
		Information: information,
		LinkLogo:    logo,
	}, nil
}

// ValidateAbout 校验About Field
func (sv *SiteValidate) ValidateAbout(field string) string {
	field = strings.TrimSpace(field)
	if field == "" {
		return ""
	}
	if field == "me" || field == "station" {
		return field
	}
	return ""
}

// ValidateLogoUpload 校验友链 Logo 图片格式和大小。
func (sv *SiteValidate) ValidateLogoUpload(
	header *multipart.FileHeader,
	file multipart.File,
) error {
	if header == nil || file == nil {
		return errors.New("请上传网站 Logo")
	}
	if header.Size <= 0 || header.Size > 5<<20 {
		return errors.New("Logo 图片大小需要为 1B 到 5MB")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return errors.New("Logo 图片读取失败")
	}
	config, format, err := image.DecodeConfig(file)
	if err != nil || (format != "jpeg" && format != "png") {
		return errors.New("Logo 仅支持 JPG、JPEG 或 PNG")
	}
	if config.Width <= 0 || config.Height <= 0 ||
		config.Width > friendLinkLogoMaxSide || config.Height > friendLinkLogoMaxSide {
		return fmt.Errorf("Logo 宽高不能超过 %d 像素", friendLinkLogoMaxSide)
	}
	_, _ = file.Seek(0, io.SeekStart)
	return nil
}

// SaveLogoFile 将 Logo 统一转为 JPEG，并先保存到 static/friendlink 下的唯一临时文件。
func (sv *SiteValidate) SaveLogoFile(
	_ *multipart.FileHeader,
	file multipart.File,
	siteName string,
) (SavedFriendLinkLogo, error) {
	var saved SavedFriendLinkLogo
	if file == nil {
		return saved, errors.New("Logo 图片为空")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return saved, errors.New("Logo 图片读取失败")
	}
	source, _, err := image.Decode(file)
	if err != nil {
		return saved, errors.New("Logo 图片解析失败")
	}
	baseName := "logo" + sanitizeFriendLinkName(siteName)
	if baseName == "logo" {
		return saved, errors.New("站点名称无法用于 Logo 文件名")
	}
	saveDir := filepath.Join("static", friendLinkLogoDir)
	if err := os.MkdirAll(saveDir, 0o755); err != nil {
		return saved, err
	}

	// JPEG 不支持透明通道。根据可见像素亮度选择底色，避免白色 Logo
	// 被白色背景吞掉，也避免深色 Logo 落在深色背景上不可见。
	canvas := image.NewRGBA(source.Bounds())
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{C: logoBackground(source)}, image.Point{}, draw.Src)
	draw.Draw(canvas, canvas.Bounds(), source, source.Bounds().Min, draw.Over)

	temp, err := os.CreateTemp(saveDir, ".friendlink-logo-*.tmp")
	if err != nil {
		return saved, fmt.Errorf("创建 Logo 临时文件失败：%w", err)
	}
	tempName := filepath.Base(temp.Name())
	defer func() {
		if err != nil {
			_ = os.Remove(temp.Name())
		}
	}()
	if encodeErr := jpeg.Encode(temp, canvas, &jpeg.Options{Quality: friendLinkLogoQuality}); encodeErr != nil {
		_ = temp.Close()
		err = fmt.Errorf("保存 Logo 失败：%w", encodeErr)
		return saved, err
	}
	if err = temp.Close(); err != nil {
		err = fmt.Errorf("关闭 Logo 临时文件失败：%w", err)
		return saved, err
	}
	if err = os.Chmod(temp.Name(), 0o644); err != nil {
		err = fmt.Errorf("设置 Logo 文件权限失败：%w", err)
		return saved, err
	}
	return SavedFriendLinkLogo{
		BaseName: baseName,
		TempName: tempName,
	}, nil
}

// CommitLogoFile 将临时 Logo 提交为 logo+站点名称.jpg。
func (sv *SiteValidate) CommitLogoFile(logo SavedFriendLinkLogo) error {
	sourcePath, err := friendLinkLogoPath(logo.TempName, ".tmp")
	if err != nil {
		return err
	}
	targetPath, err := friendLinkLogoPath(logo.BaseName+".jpg", ".jpg")
	if err != nil {
		return err
	}

	// Linux 可直接原子覆盖；Windows 不允许 Rename 覆盖已有文件，
	// 此时先备份旧 Logo，提交新文件后再清理备份。
	renameErr := os.Rename(sourcePath, targetPath)
	if renameErr == nil {
		return nil
	}
	backupPath := targetPath + fmt.Sprintf(".backup-%d", time.Now().UnixNano())
	if err := os.Rename(targetPath, backupPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("提交 Logo 失败：%w", renameErr)
		}
		return fmt.Errorf("备份旧 Logo 失败：%w", err)
	}
	if err := os.Rename(sourcePath, targetPath); err != nil {
		if restoreErr := os.Rename(backupPath, targetPath); restoreErr != nil {
			return fmt.Errorf("提交 Logo 失败：%w；恢复旧 Logo 失败：%v", err, restoreErr)
		}
		return fmt.Errorf("提交 Logo 失败：%w", err)
	}
	_ = os.Remove(backupPath)
	return nil
}

// RemoveLogoFile 删除申请失败时遗留的临时 Logo，不触碰最终文件。
func (sv *SiteValidate) RemoveLogoFile(tempName string) error {
	path, err := friendLinkLogoPath(tempName, ".tmp")
	if err != nil {
		return err
	}
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func friendLinkLogoPath(fileName, suffix string) (string, error) {
	fileName = strings.TrimSpace(fileName)
	if fileName == "" || filepath.Base(fileName) != fileName ||
		strings.ContainsAny(fileName, `/\`) ||
		!strings.HasSuffix(strings.ToLower(fileName), suffix) {
		return "", errors.New("Logo 文件名无效")
	}
	return filepath.Join("static", friendLinkLogoDir, fileName), nil
}

func sanitizeFriendLinkName(name string) string {
	var builder strings.Builder
	for _, char := range strings.TrimSpace(name) {
		if unicode.IsLetter(char) || unicode.IsDigit(char) || char == '-' || char == '_' {
			builder.WriteRune(char)
		} else {
			builder.WriteRune('_')
		}
	}
	return strings.Trim(builder.String(), "_")
}

// logoBackground 为透明 Logo 选择对比度更高的 JPEG 底色。
func logoBackground(source image.Image) color.RGBA {
	bounds := source.Bounds()
	step := max(1, min(bounds.Dx(), bounds.Dy())/256)
	var luminance float64
	var visible int
	transparent := false
	for y := bounds.Min.Y; y < bounds.Max.Y; y += step {
		for x := bounds.Min.X; x < bounds.Max.X; x += step {
			pixel := color.NRGBAModel.Convert(source.At(x, y)).(color.NRGBA)
			if pixel.A < 16 {
				transparent = true
				continue
			}
			luminance += 0.299*float64(pixel.R) + 0.587*float64(pixel.G) + 0.114*float64(pixel.B)
			visible++
		}
	}
	if transparent && visible > 0 && luminance/float64(visible) > 200 {
		return color.RGBA{R: 17, G: 23, B: 34, A: 255}
	}
	return color.RGBA{R: 255, G: 255, B: 255, A: 255}
}

func (sv *SiteValidate) ValidateLink(link string) (string, error) {
	l := strings.TrimSpace(link)
	if l == "" {
		return "", ErrLinkEmpty
	}
	if utf8.RuneCountInString(l) > MaxLinkLength {
		return "", ErrLinkTooLong
	}
	if sv.cotainsIllegalChar(link) {
		return "", ErrLinkInvalidContent
	}
	u, err := url.Parse(l)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", ErrLinkInvalidContent
	}
	return l, nil
}

func (sv *SiteValidate) ValidateLinkName(linkName string) (string, error) {
	name := strings.TrimSpace(linkName)
	if name == "" {
		return "", ErrLinkNameEmpty
	}
	if utf8.RuneCountInString(name) > MaxLinkNameLength {
		return "", ErrLinkNameTooLong
	}
	if sv.cotainsIllegalChar(name) {
		return "", ErrLinkNameInvalidContent
	}
	return name, nil
}

func (sv *SiteValidate) ValidateInformation(information string) (string, error) {
	i := strings.TrimSpace(information)
	if i == "" {
		return "", ErrInformationEmpty
	}
	if utf8.RuneCountInString(i) > MaxInformationLength {
		return "", ErrInformationTooLong
	}
	if sv.cotainsIllegalChar(i) {
		return "", ErrInformationInvalidContent
	}
	return i, nil
}

// containsIllegalChar 拒绝控制字符与零宽字符
func (sv *SiteValidate) cotainsIllegalChar(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) {
			return true
		}
		switch r {
		case '\u200b', '\u200c', '\u200d', '\ufeff': // 零宽空格/连接符/BOM
			return true
		}
	}
	return false
}
