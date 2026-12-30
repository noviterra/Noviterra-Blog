package logic

import (
	"context"

	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/article/svc"
	"Noviterra/server/rpc/article/types/articlerpc"

	"go.uber.org/zap"
)

type GetArchiveLogic struct {
	*zap.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetArchiveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArchiveLogic {
	return &GetArchiveLogic{
		Logger: zap.L(),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// 得到文章归档
func (l *GetArchiveLogic) GetArchive(in *articlerpc.GetArchiveRequest) (*articlerpc.GetArchiveResponse, error) {

	resp := new(articlerpc.GetArchiveResponse)
	// 请求体为空 不需要校验参数

	// 查库 进行列表映射
	list, err := l.svcCtx.ArticleRepository.GetArchiveList(l.ctx)
	if err != nil {
		l.Error("数据库操作失败：查询文章归档列表失败",
			zap.Any("error", err),
		)
		return l.svcCtx.ArticleResponse.FailGetArchiveResponse(resp, "数据库操作失败！",
			errcode.InternalError, errcode.GetArticleArchiveFail)
	}
	if len(list) == 0 {
		l.Info("文章归档列表为空",
			zap.Any("archive-count", len(list)),
		)
	}

	l.Info("获取文章归档列表成功",
		zap.Any("archive-count", len(list)),
	)
	return l.svcCtx.ArticleResponse.SuccessGetArchiveResponse(resp, "列表加载完成！ ", list)
}
