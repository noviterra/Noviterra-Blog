package logic

import (
	"context"
	"errors"
	"testing"

	"Noviterra/server/app/comment/commentrpc/types/commentrpc"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type interactionCacheStub struct {
	user string
	err  error
}

func (s *interactionCacheStub) IsLiked(_ context.Context, _ int64, id string) (bool, error) {
	s.user = id
	return true, nil
}
func (s *interactionCacheStub) IsCollect(_ context.Context, _ int64, id string) (bool, error) {
	s.user = id
	return false, nil
}
func (s *interactionCacheStub) GetLikeCount(context.Context, int64) (int64, error)    { return 7, s.err }
func (s *interactionCacheStub) GetCollectCount(context.Context, int64) (int64, error) { return 3, nil }

func TestInteractionCountsAndAuthenticatedState(t *testing.T) {
	cd := ctxdata.NewCtxData()
	for _, user := range []string{"", "reader"} {
		ctx := cd.StoreUserIDInContext(context.Background(), user)
		cache := &interactionCacheStub{}
		logic := GetArticleInteractionLogic{
			ctx:          ctx,
			ctxdata:      cd,
			commentCache: cache,
			Logger:       logx.WithContext(ctx),
		}
		in := &commentrpc.GetArticleInteractionRequest{ArticleID: 123}
		out, err := logic.GetArticleInteraction(in)
		if err != nil || out.GetResp().GetCode() != errcode.Success ||
			out.GetLoggedIn() != (user != "") || out.GetLiked() != (user != "") || out.GetCollected() ||
			out.GetLikeCount() != 7 || out.GetCollectCount() != 3 || cache.user != user {
			t.Fatalf("unexpected interaction %v, err=%v", out, err)
		}
		cache.err = errors.New("cache down")
		out, err = logic.GetArticleInteraction(in)
		if err != nil || out.GetResp().GetCode() != errcode.GetArticleInteractionFail {
			t.Fatalf("cache error was not preserved: %v, err=%v", out, err)
		}
	}
}
