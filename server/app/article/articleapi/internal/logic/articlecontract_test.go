package logic

import (
	"context"
	"mime/multipart"
	"testing"

	"Noviterra/server/app/article/articleapi/internal/types"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/app/internal/interceptor"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
)

const testPublishedID = int64(99999999999999999)

type articleContractStub struct{ t *testing.T }

func (s articleContractStub) checkFilters(page, size int32, cat, tag, order string) {
	s.t.Helper()
	if page != 2 || size != 10 || cat != "engineering" || tag != "go" || order != "oldest" {
		s.t.Fatalf("filters not mapped: %d %d %q %q %q", page, size, cat, tag, order)
	}
}
func (s articleContractStub) GetArticleList(_ context.Context, in *articlerpc.GetArticleListRequest, _ ...grpc.CallOption) (*articlerpc.GetArticleListResponse, error) {
	s.checkFilters(in.Page, in.PageSize, in.Category, in.Tag, in.Sort)
	return &articlerpc.GetArticleListResponse{
		TotalCount: 21,
		Resp:       &articlerpc.Response{Status: errcode.RequestSuccess},
	}, nil
}
func (s articleContractStub) SearchArticle(_ context.Context, in *articlerpc.SearchArticleRequest, _ ...grpc.CallOption) (*articlerpc.SearchArticleResponse, error) {
	s.checkFilters(in.Page, in.PageSize, in.Category, in.Tag, in.Sort)
	if in.Query != "golang" {
		s.t.Fatalf("search query not mapped: %q", in.Query)
	}
	return &articlerpc.SearchArticleResponse{
		TotalCount: 13,
		Resp:       &articlerpc.Response{Status: errcode.RequestSuccess},
	}, nil
}
func (s articleContractStub) PublishArticle(_ context.Context, in *articlerpc.PublishArticleRequest, _ ...grpc.CallOption) (*articlerpc.PublishArticleResponse, error) {
	if in.Category != "engineering" {
		s.t.Fatalf("publish category not mapped: %q", in.Category)
	}
	return &articlerpc.PublishArticleResponse{
		ArticleID: testPublishedID,
		Resp:      &articlerpc.Response{Status: errcode.RequestSuccess},
	}, nil
}
func (s articleContractStub) UpdateArticleCover(_ context.Context, in *articlerpc.UpdateArticleCoverRequest, _ ...grpc.CallOption) (*articlerpc.UpdateArticleCoverResponse, error) {
	if in.ArticleID != testPublishedID {
		s.t.Fatalf("cover updated for wrong article: %v", in)
	}
	return &articlerpc.UpdateArticleCoverResponse{Resp: &articlerpc.Response{Status: errcode.RequestSuccess}}, nil
}

type coverStorageStub struct{}

func (coverStorageStub) ValidateCoverUpload(*multipart.FileHeader, multipart.File) error { return nil }
func (coverStorageStub) SaveImageFile(*multipart.FileHeader, multipart.File, string, int64) (string, error) {
	return "cover.jpg", nil
}

func TestArticlePaginationAndPublishContract(t *testing.T) {
	cd := ctxdata.NewCtxData()
	ctx := cd.StoreUserRoleInContext(cd.StoreUserIDInContext(context.Background(), "123456"), 1)
	logger := logx.WithContext(ctx)
	client := articleContractStub{t}
	tokens := interceptor.NewServiceTokenInterceptor(cd, interceptor.ServiceTokenConfig{})
	l := GetArticleListLogic{
		ctx:                     ctx,
		Logger:                  logger,
		articleModel:            client,
		serviceTokenInterceptor: tokens,
	}
	list, err := l.GetArticleList(&types.GetArticleListRequest{
		Page:     2,
		PageSize: 10,
		Category: "engineering",
		Tag:      "go",
		Sort:     "oldest",
	})
	if err != nil || list.TotalCount != 21 || list.ArticlesList == nil || list.Resp.Code != errcode.Success {
		t.Fatalf("unexpected list=%v err=%v", list, err)
	}
	s := SearchArticleLogic{
		ctx:                     ctx,
		Logger:                  logger,
		articleModel:            client,
		serviceTokenInterceptor: tokens,
	}
	results, err := s.SearchArticle(&types.SearchArticleRequest{
		Query:    "golang",
		Page:     2,
		PageSize: 10,
		Category: "engineering",
		Tag:      "go",
		Sort:     "oldest",
	})
	if err != nil || results.TotalCount != 13 || results.ArticlesList == nil || results.Resp.Code != errcode.Success {
		t.Fatalf("unexpected results=%v err=%v", results, err)
	}
	p := PublishArticleLogic{
		ctx:                     ctx,
		Logger:                  logger,
		articleModel:            client,
		ctxdata:                 cd,
		commentValidate:         coverStorageStub{},
		serciceTokenInterceptor: tokens,
	}
	out, err := p.PublishArticle(&types.PublishArticleRequest{
		Title:       "title",
		Content:     "body",
		Information: "summary",
		Category:    "engineering",
		Tags:        []string{"go"},
	}, nil, nil)
	if err != nil || out.ArticleID != "99999999999999999" || out.Code != errcode.Success {
		t.Fatalf("unexpected publication=%v err=%v", out, err)
	}
}
