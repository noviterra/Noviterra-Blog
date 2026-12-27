// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"

	"Noviterra/server/app/article/articleapi/internal/svc"
	"Noviterra/server/app/article/articleapi/internal/types"
	"Noviterra/server/app/article/articlerpc/types/articlerpc"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type GetArchiveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 归档 时间轴展示博客与
func NewGetArchiveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArchiveLogic {
	return &GetArchiveLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetArchiveLogic) GetArchive() (resp *types.GetArchiveResponse, err error) {
	resp = new(types.GetArchiveResponse)

	ctx := metadata.AppendToOutgoingContext(l.ctx,
		"service-token", l.svcCtx.ServiceTokenInterceptor.GetServiceTokenInConf(),
		"skip-token", l.svcCtx.ServiceTokenInterceptor.GetSkipTokenInConf(),
	)

	// 调用核心业务函数
	rep, err := l.svcCtx.ArticleModel.GetArchive(ctx, &articlerpc.GetArchiveRequest{})
	if err != nil {
		l.Errorw("获取文章归档：RPC 调用失败",
			logx.Field("rpc", "GetArchive"),
			logx.Field("error", err),
		)
		resp.ArticleList = nil
		return l.failGetArchiveResponseWithErr(resp, err, errcode.InvalidParam, errcode.Failed)
	}
	if rep.Resp.Code != 0 {
		l.Errorw("获取文章归档：RPC 返回业务失败",
			logx.Field("rpc", "GetArchive"),
			logx.Field("code", rep.Resp.Code),
			logx.Field("status", rep.Resp.Status),
		)
		return l.failGetArchiveResponse(resp, rep.Resp.Message, errcode.InvalidParam, int(rep.Resp.Code))
	}

	l.Infow("获取文章归档成功")
	return l.successGetArchiveResponse(resp, rep)
}

// 非基础响应体即非Response响应体 一律绑定到其下的结构体中

func (l *GetArchiveLogic) failGetArchiveResponse(resp *types.GetArchiveResponse, msg string, status, code int) (*types.GetArchiveResponse, error) {
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: msg,
	}
	resp.ArticleList = nil

	return resp, nil
}

// 直接将错误拼接入msg 核心业务返回的err 都是自定义的
func (l *GetArchiveLogic) failGetArchiveResponseWithErr(resp *types.GetArchiveResponse, err error, status, code int) (*types.GetArchiveResponse, error) {
	resp.Resp = types.Response{
		Status:  status,
		Code:    code,
		Message: "服务错误：" + err.Error(),
	}
	resp.ArticleList = nil

	return resp, nil
}

func (l *GetArchiveLogic) successGetArchiveResponse(resp *types.GetArchiveResponse, rep *articlerpc.GetArchiveResponse) (*types.GetArchiveResponse, error) {
	resp.Resp = types.Response{
		Status:  errcode.RequestSuccess,
		Code:    errcode.Success,
		Message: "归档加载完成！",
	}

	// 数据映射
	result := make([]types.ArchiveArticle, 0)
	for _, archive := range rep.Archives {
		var a types.ArchiveArticle
		a.Title = archive.Title
		a.Action = archive.Action
		a.ActionTime = archive.Time

		result = append(result, a)
	}
	resp.ArticleList = result

	return resp, nil
}
