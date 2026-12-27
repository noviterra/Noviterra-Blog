package logic

import (
	"context"

	"Noviterra/server/app/article/articlerpc/internal/svc"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetArchiveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetArchiveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArchiveLogic {
	return &GetArchiveLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 得到文章归档
func (l *GetArchiveLogic) GetArchive(in *articlerpc.GetArchiveRequest) (*articlerpc.GetArchiveResponse, error) {
	// todo: add your logic here and delete this line
	resp := new(articlerpc.GetArchiveResponse)
	// 请求体为空 不需要校验参数

	// 查库 进行列表映射
	list, err := l.svcCtx.ArticleRepository.GetArchiveList(l.ctx)
	if err != nil {
		l.Errorw("数据库操作失败：查询文章归档列表失败",
			logx.Field("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArchiveResponse(resp, "数据库操作失败！",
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
	return l.svcCtx.ArticleResponse.SuccessGetArchiveResponse(resp, "列表加载完成！ ", list)
}
