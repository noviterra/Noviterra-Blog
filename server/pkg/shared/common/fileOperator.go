package common

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type FileOperator struct {
	root string
}

func NewFileOpeartor(root string) *FileOperator {
	if root == "" {
		root = "."
	}
	return &FileOperator{
		root: root,
	}
}

// SaveImageFile 保存图片类型文件
func (fo *FileOperator) SaveImageFile(
	field, address, fileName string,
	file io.Reader,
) error {
	// 文件名
	if fileName == "" || filepath.Base(fileName) != fileName || strings.ContainsAny(fileName, `/\`) {
		return errors.New("文件名不合法！")
	}
	// address 限制前缀为/static 并且不能包含..
	if !strings.HasPrefix(address, "/static/") || strings.Contains(address, "..") {
		return errors.New("存储路径不合法！")
	}

	// 磁盘落点：FromSlash 把 URL 分隔符转成平台分隔符；Join 自带 Clean
	target := filepath.Join(fo.root, filepath.FromSlash(address), fileName)

	// 保存路径在 root/static 之内
	absRoot, err := filepath.Abs(filepath.Join(fo.root, "static"))
	if err != nil {
		return errors.New("存储根目录无效！")
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return errors.New("存储路径无效！")
	}
	if !strings.HasPrefix(absTarget, absRoot+string(os.PathSeparator)) {
		return errors.New("非法路径！")
	}

	if err = os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return errors.New("存储目录创建失败！")
	}

	// 统一转码 PNG在JPEG不支持透明通道 铺白底后转成JPEG 保证内容与.jpg文件名一致
	content, err := io.ReadAll(file)
	if err != nil {
		return errors.New("文件读取失败！")
	}
	content, err = normalizeImageJPEG(content)
	if err != nil {
		return err
	}

	// 文件不完整则直接删除文件
	tmp := target + ".part"
	dst, err := os.Create(tmp)
	if err != nil {
		return errors.New("文件创建失败！")
	}
	if _, err = dst.Write(content); err != nil {
		_ = dst.Close()
		_ = os.Remove(tmp)
		return errors.New("文件写入失败！")
	}
	if err = dst.Close(); err != nil {
		_ = os.Remove(tmp)
		return errors.New("文件关闭失败！")
	}
	if err = os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return errors.New("文件保存失败！")
	}

	return nil
}

// normalizeImageJPEG JPEG内容原样返回 PNG内容解码后铺白底转码为JPEG
func normalizeImageJPEG(content []byte) ([]byte, error) {
	if !bytes.HasPrefix(content, []byte("\x89PNG")) {
		return content, nil
	}

	source, _, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, errors.New("图片解码失败！")
	}
	canvas := image.NewRGBA(source.Bounds())
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(canvas, canvas.Bounds(), source, source.Bounds().Min, draw.Over)

	var out bytes.Buffer
	if err := jpeg.Encode(&out, canvas, &jpeg.Options{Quality: 90}); err != nil {
		return nil, errors.New("图片转码失败！")
	}
	return out.Bytes(), nil
}
