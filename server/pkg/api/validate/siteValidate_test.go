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
	"testing"
)

func TestFriendLinkLogoBackgroundContrast(t *testing.T) {
	canvas := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	canvas.Set(2, 2, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	if got := logoBackground(canvas); got.R >= 200 {
		t.Fatalf("white transparent logo should use dark background: %#v", got)
	}

	canvas.Set(2, 2, color.NRGBA{R: 20, G: 20, B: 20, A: 255})
	if got := logoBackground(canvas); got.R <= 200 {
		t.Fatalf("dark transparent logo should use light background: %#v", got)
	}
}

func TestFriendLinkLogoLifecycleKeepsExistingLogoOnFailure(t *testing.T) {
	t.Chdir(t.TempDir())

	storage := NewSiteValidate()
	saved := saveTestFriendLinkLogo(t, storage, "示例站")
	finalPath := filepath.Join("static", "friendlink", saved.BaseName+".jpg")
	if saved.BaseName != "logo示例站" {
		t.Fatalf("unexpected logo identifier: %q", saved.BaseName)
	}
	if err := os.MkdirAll(filepath.Dir(finalPath), 0o755); err != nil {
		t.Fatal(err)
	}
	oldLogo := []byte("existing-approved-logo")
	if err := os.WriteFile(finalPath, oldLogo, 0o644); err != nil {
		t.Fatal(err)
	}

	// 申请失败只清理临时文件，不能破坏已经审核通过的旧 Logo。
	if err := storage.RemoveLogoFile(saved.TempName); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(finalPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, oldLogo) {
		t.Fatal("failed application modified the existing friend-link logo")
	}

	saved = saveTestFriendLinkLogo(t, storage, "示例站")
	if err := storage.CommitLogoFile(saved); err != nil {
		t.Fatal(err)
	}
	content, err = os.ReadFile(finalPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(content) < 3 || string(content[:3]) != "\xff\xd8\xff" {
		t.Fatal("friend-link logo was not committed as JPEG")
	}
	if _, err := os.Stat(filepath.Join("static", "friendlink", saved.TempName)); !os.IsNotExist(err) {
		t.Fatalf("temporary logo still exists: %v", err)
	}
	if err := storage.RemoveLogoFile(saved.BaseName + ".jpg"); err == nil {
		t.Fatal("final logo must not be accepted as a temporary file")
	}
}

func saveTestFriendLinkLogo(
	t *testing.T,
	storage *SiteValidate,
	siteName string,
) SavedFriendLinkLogo {
	t.Helper()

	var raw bytes.Buffer
	source := image.NewRGBA(image.Rect(0, 0, 8, 8))
	source.Set(0, 0, color.RGBA{R: 80, G: 120, B: 220, A: 255})
	if err := png.Encode(&raw, source); err != nil {
		t.Fatal(err)
	}

	header := &multipart.FileHeader{
		Filename: "logo.png",
		Size:     int64(raw.Len()),
		Header:   textproto.MIMEHeader{"Content-Type": []string{"image/png"}},
	}
	file, err := (&multipartFormFile{Reader: bytes.NewReader(raw.Bytes())}).open()
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := storage.ValidateLogoUpload(header, file); err != nil {
		t.Fatal(err)
	}
	saved, err := storage.SaveLogoFile(header, file, siteName)
	if err != nil {
		t.Fatal(err)
	}
	return saved
}
