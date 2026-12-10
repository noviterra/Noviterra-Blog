package validate

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveAvatarImageNormalizesToJPEGAndRemovesByOwner(t *testing.T) {
	t.Chdir(t.TempDir())

	var raw bytes.Buffer
	src := image.NewRGBA(image.Rect(0, 0, 4, 4))
	src.Set(0, 0, color.RGBA{R: 255, A: 255})
	if err := png.Encode(&raw, src); err != nil {
		t.Fatal(err)
	}

	header := &multipart.FileHeader{
		Filename: "portrait.png",
		Size:     int64(raw.Len()),
		Header:   textproto.MIMEHeader{"Content-Type": []string{"image/png"}},
	}
	file, err := (&multipartFormFile{Reader: bytes.NewReader(raw.Bytes())}).open()
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	storage := NewUserAvatarValidate()
	filename, err := storage.SaveAvatarImage(header, file, "123456")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(filename, "avatar123456time") || !strings.HasSuffix(filename, ".jpg") {
		t.Fatalf("unexpected filename: %q", filename)
	}
	path := filepath.Join("static", "useravatar", filename)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 3 || string(data[:3]) != "\xff\xd8\xff" {
		t.Fatal("avatar was not encoded as JPEG")
	}
	if err := storage.RemoveAvatarImage("654321", filename); err == nil {
		t.Fatal("another user should not be able to remove the avatar")
	}
	if err := storage.RemoveAvatarImage("123456", filename); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("avatar still exists after removal: %v", err)
	}
}

type multipartFormFile struct {
	*bytes.Reader
}

func (f *multipartFormFile) open() (multipart.File, error) {
	return &memoryMultipartFile{Reader: f.Reader}, nil
}

type memoryMultipartFile struct {
	*bytes.Reader
}

func (f *memoryMultipartFile) Close() error { return nil }
