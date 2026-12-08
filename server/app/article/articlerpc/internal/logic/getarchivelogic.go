package logic

import (
	"Noviterra/server/app/model"
	"Noviterra/server/pkg/shared/errcode"
	"context"

	"Noviterra/server/app/article/articlerpc/internal/svc"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type (
	getArchiveArticleRepository interface {
		GetArchiveList(ctx context.Context) ([]model.ArticleArchive, error)
	}
	getArchiveArticleResponse interface {
		SuccessGetArchiveResponse(resp *articlerpc.GetArchiveResponse, msg string, archives []model.ArticleArchive) (*articlerpc.GetArchiveResponse, error)
		FailGetArchiveResponse(resp *articlerpc.GetArchiveResponse, msg string, status int32, code int64) (*articlerpc.GetArchiveResponse, error)
		FailGetArchiveResponseWithErr(resp *articlerpc.GetArchiveResponse, err error) (*articlerpc.GetArchiveResponse, error)
	}
)

type GetArchiveLogic struct {
	ctx               context.Context
	articleRepository getArchiveArticleRepository
	logx.Logger
	articleResponse getArchiveArticleResponse
}

func NewGetArchiveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArchiveLogic {
	return &GetArchiveLogic{
		ctx:               ctx,
		articleRepository: svcCtx.ArticleRepository,
		Logger:            logx.WithContext(ctx),
		articleResponse:   svcCtx.ArticleResponse,
	}
}

// 得到文章归档
func (l *GetArchiveLogic) GetArchive(in *articlerpc.GetArchiveRequest) (*articlerpc.GetArchiveResponse, error) {
	// todo: add your logic here and delete this line
	resp := new(articlerpc.GetArchiveResponse)
	// 请求体为空 不需要校验参数

	// 查库 进行列表映射
	list, err := l.articleRepository.GetArchiveList(l.ctx)
	if err != nil {
		l.Errorw("数据库操作失败：查询文章归档列表失败",
			logx.Field("error", err),
		)
		return l.articleResponse.FailGetArchiveResponse(resp, "数据库操作失败！",
			errcode.InternalError, errcode.GetArticleArchiveFail)
	}
	if len(list) == 0 {
		l.Infow("文章归档列表为空",
			logx.Field("archive-count", len(list)),
		)
	}

	l.Infow("获取文章归档列表成功",
		logx.Field("archive-count", len(list)),
	)
	return l.articleResponse.SuccessGetArchiveResponse(resp, "列表加载完成！ ", list)
}
