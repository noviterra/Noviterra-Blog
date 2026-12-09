package logic

import (
	"context"
	"testing"

	"Noviterra/server/app/model"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/shared/errcode"
)

func TestArticleDetailVisibilityAndFields(t *testing.T) {
	for _, tc := range []struct {
		status int32
		viewer string
		want   int64
	}{
		{model.ArticlePublished, "", errcode.Success},
		{model.ArticleDraft, "", errcode.ArticleNotFound},
		{model.ArticleDraft, "owner", errcode.Success},
		{model.ArticlePrivate, "other", errcode.ArticleNotFound},
		{model.ArticlePrivate, "owner", errcode.Success},
		{model.ArticleDeleted, "owner", errcode.ArticleNotFound},
	} {
		cd := ctxdata.NewCtxData()
		l := GetArticleDetailLogic{
			ctx:             cd.StoreUserIDInContext(context.Background(), tc.viewer),
			ctxdata:         cd,
			articleResponse: response.NewArticleResponse(),
		}
		out, err := l.visibleDetail(nil, &model.Article{
			Status:      tc.status,
			PublisherID: "owner",
			UpdatedAt:   123,
		})
		if err != nil || out.GetResp().GetCode() != tc.want {
			t.Fatalf("case=%+v out=%v err=%v", tc, out, err)
		}
		if tc.want == errcode.Success && (out.GetA().GetPublisherID() != "owner" || out.GetA().GetUpdatedAt() != 123 || out.GetA().GetStatus() != tc.status) {
			t.Fatalf("bad article mapping: %v", out.GetA())
		}
		if tc.want != errcode.Success && out.GetA() != nil {
			t.Fatalf("private article leaked: %v", out.GetA())
		}
	}
}
