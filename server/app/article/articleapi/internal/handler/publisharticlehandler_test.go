package handler

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"Noviterra/server/app/article/articleapi/internal/types"
	"Noviterra/server/pkg/shared/errcode"
)

func TestPublishWithoutCoverReturnsDomainError(t *testing.T) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for key, value := range map[string]string{
		"title":       "title",
		"content":     "content",
		"tags":        "go",
		"information": "summary",
	} {
		if err := form.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/novblog/article/publish", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	PublishArticleHandler(nil)(w, r)
	var out types.PublishArticleResponse
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusBadRequest || out.Code != errcode.ValidateArticleCoverFail || out.ArticleID != "" {
		t.Fatalf("status=%d body=%s", w.Code, w.Body)
	}
}
