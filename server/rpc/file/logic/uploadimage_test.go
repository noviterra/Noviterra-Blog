package logic

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"Noviterra/server/infrastructure/storage/files"
	"Noviterra/server/pkg/rpc/response"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/rpc/file/svc"
	"Noviterra/server/rpc/file/types/filerpc"

	"go.uber.org/zap/zaptest"
)

func TestImageUpload(t *testing.T) {
	root := t.TempDir()
	data := ctxdata.NewCtxData()
	deps := &svc.ServiceContext{Ctxdata: data, FileResponse: response.NewFileResponse(), FileOperator: files.NewFileOperator(root)}
	l := NewUploadImageLogic(data.StoreUserIDInContext(t.Context(), "author"), deps)
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	in := &filerpc.UploadImageRequest{OperatorID: "author", Field: "avatar", OriginalName: "photo.png", Content: buf.Bytes()}
	l.Logger = zaptest.NewLogger(t)
	out, err := l.UploadImage(in)
	if err != nil || out.GetFile().GetFileName() == "" {
		t.Fatalf("upload: %v, %v", out, err)
	}
	b, err := os.ReadFile(filepath.Join(root, "static", "useravatar", out.File.FileName))
	if err != nil || !bytes.HasPrefix(b, []byte{0xff, 0xd8}) {
		t.Fatalf("expected jpeg: %v", err)
	}
	in.OperatorID = "another"
	if r, _ := l.UploadImage(in); r.GetResp().GetStatus() != 403 {
		t.Fatalf("wrong owner accepted: %v", r)
	}
	in.OperatorID = "author"
	in.Content = []byte("invalid image")
	if r, _ := l.UploadImage(in); r.GetResp().GetStatus() != 400 {
		t.Fatalf("invalid image accepted: %v", r)
	}
}
