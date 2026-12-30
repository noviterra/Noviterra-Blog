package api

import (
	"errors"
	"fmt"

	types "Noviterra/server/api/dto/article"
	"Noviterra/server/api/response"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/article/types/articlerpc"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type ArticleAPI struct {
	Base
	Client articlerpc.ArticleServiceClient
}

func (a *ArticleAPI) DeleteArticle(c *gin.Context) {
	req := new(types.DeleteArticleRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			a.Error("删除文章：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, articleFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		a.Error("删除文章：参数校验失败",
			zap.Any("error", err),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	// 从上下文中获取用户ID
	publisherID := a.CtxData.GetUserIDFromContext(c.Request.Context())
	if publisherID == "" {
		a.Error("删除文章：身份校验失败",
			zap.Any("article-id", req.ArticleID),
		)

		response.Fail(c, "用户ID为空！", errcode.InvalidParam, errcode.Failed)
		return
	}

	// 获取用户身份权限
	role := a.CtxData.GetUserRoleFromContext(c.Request.Context())
	if role < 1 { // 1管理员 2站主
		a.Error("删除文章：操作权限不足",
			zap.Any("publisher-id", publisherID),
			zap.Any("publisher-role", role),
			zap.Any("article-id", req.ArticleID),
		)

		response.Fail(c, "用户身份权限不足！", errcode.InvalidParam, errcode.Failed)
		return
	}

	// 用户信息与服务凭证注入metadata中
	ctx := a.userContext(c, publisherID)

	rep, err := a.Client.DeleteArticle(ctx, &articlerpc.DeleteArticleRequest{
		ArticleID: req.ArticleID,
	})
	if err != nil {
		a.Error("删除文章：RPC 调用失败",
			zap.Any("rpc", "DeleteArticle"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("publisher-id", publisherID),
			zap.Any("publisher-role", role),
			zap.Any("error", err),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		a.Error("删除文章：RPC 返回业务失败",
			zap.Any("rpc", "DeleteArticle"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("publisher-id", publisherID),
			zap.Any("publisher-role", role),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, errcode.InvalidParam, int(rep.Code))
		return
	}

	a.Info("删除文章成功",
		zap.Any("article-id", req.ArticleID),
		zap.Any("publisher-id", publisherID),
		zap.Any("publisher-role", role),
	)

	response.Success(c, fmt.Sprintf("文章：%d删除成功！", req.ArticleID))
}

func (a *ArticleAPI) PublishArticle(c *gin.Context) {
	// 封面先经file服务上传，发布请求仅提交返回的封面文件名
	req := new(types.PublishArticleRequest)
	if err := c.ShouldBind(req); err != nil {
		a.Debug("发布文章：参数无效",
			zap.Any("code", errcode.ValidateArticleRequestParamFail),
		)

		response.FailPublishArticle(c, "参数无效："+err.Error(), errcode.InvalidParam, errcode.ValidateArticleRequestParamFail)
		return
	}

	// 参数格式校验
	if err := check.Struct(req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			a.Error("发布文章：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailPublishArticle(c, articleFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		a.Error("发布文章：参数校验失败",
			zap.Any("error", err),
		)

		response.FailPublishArticle(c, "文章发布失败", errcode.InternalError, errcode.PublishArticleFail)
		return
	}

	// 从上下文中获取用户ID
	publisherID := a.CtxData.GetUserIDFromContext(c.Request.Context())
	if publisherID == "" {
		a.Error("发布文章：身份校验失败")

		response.FailPublishArticle(c, "用户ID为空！", errcode.InvalidParam, errcode.Failed)
		return
	}

	// 获取用户身份权限
	role := a.CtxData.GetUserRoleFromContext(c.Request.Context())
	if role < 1 { // 1管理员 2站主
		a.Error("发布文章：操作权限不足",
			zap.Any("publisher-id", publisherID),
			zap.Any("publisher-role", role),
		)

		response.FailPublishArticle(c, "用户身份权限不足！", errcode.InvalidParam, errcode.Failed)
		return
	}

	// 将用户信息注入metadata
	ctx := a.userContext(c, publisherID)

	// 调用rpc服务方法 执行发布文章核心业务
	rep, err := a.Client.PublishArticle(ctx, &articlerpc.PublishArticleRequest{
		Tags:        req.Tags,
		Title:       req.Title,
		Content:     req.Content,
		Cover:       req.Cover,
		Information: req.Information,
		Category:    req.Category,
	})
	if err != nil {
		a.Error("发布文章：RPC 调用失败",
			zap.Any("rpc", "PublishArticle"),
			zap.Any("publisher-id", publisherID),
			zap.Any("publisher-role", role),
			zap.Any("error", err),
		)

		response.FailPublishArticle(c, "文章发布失败", errcode.InternalError, errcode.PublishArticleFail)
		return
	}

	if rep.GetResp() == nil || (rep.GetResp().GetCode() == errcode.Success && rep.GetArticleID() <= 0) {
		a.Error("发布文章：RPC 响应缺少状态或有效文章 ID",
			zap.Any("rpc", "PublishArticle"),
			zap.Any("publisher-id", publisherID),
		)

		response.FailPublishArticle(c, "文章发布失败", errcode.InternalError, errcode.PublishArticleFail)
		return
	}

	if rep.Resp.Code != errcode.Success {
		a.Error("发布文章：RPC 返回业务失败",
			zap.Any("rpc", "PublishArticle"),
			zap.Any("publisher-id", publisherID),
			zap.Any("publisher-role", role),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailPublishArticle(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	a.Info("发布文章成功",
		zap.Any("article-id", rep.ArticleID),
		zap.Any("publisher-id", publisherID),
		zap.Any("publisher-role", role),
	)

	response.PublishArticle(c, rep.ArticleID)
}

func (a *ArticleAPI) UpdateArticle(c *gin.Context) {
	req := new(types.UpdateArticleRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			a.Error("更新文章：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, articleFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		a.Error("更新文章：参数校验失败",
			zap.Any("error", err),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	// 从上下文中获取用户ID
	publisherID := a.CtxData.GetUserIDFromContext(c.Request.Context())
	if publisherID == "" {
		a.Error("更新文章：身份校验失败",
			zap.Any("article-id", req.ArticleID),
		)

		response.Fail(c, "用户ID为空！", errcode.InvalidParam, errcode.Failed)
		return
	}

	// 获取用户身份权限
	role := a.CtxData.GetUserRoleFromContext(c.Request.Context())
	if role < 1 { // 0为用户权限最低
		a.Error("更新文章：操作权限不足",
			zap.Any("publisher-id", publisherID),
			zap.Any("publisher-role", role),
			zap.Any("article-id", req.ArticleID),
		)

		response.Fail(c, "用户身份权限不足！", errcode.InvalidParam, errcode.Failed)
		return
	}

	// 信息注入到metadata中
	ctx := a.userContext(c, publisherID)

	// 调用rpc服务方法 执行核心业务
	rep, err := a.Client.UpdateArticle(ctx, &articlerpc.UpdateArticleRequest{
		ArticleID:   req.ArticleID,
		Title:       req.Title,
		Content:     req.Content,
		Cover:       req.Cover,
		Tags:        req.Tags,
		Information: req.Information,
		Category:    req.Category,
	})
	if err != nil {
		a.Error("更新文章：RPC 调用失败",
			zap.Any("rpc", "UpdateArticle"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("publisher-id", publisherID),
			zap.Any("publisher-role", role),
			zap.Any("error", err),
		)

		response.Fail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		a.Error("更新文章：RPC 返回业务失败",
			zap.Any("rpc", "UpdateArticle"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("publisher-id", publisherID),
			zap.Any("publisher-role", role),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, errcode.InvalidParam, int(rep.Code))
		return
	}

	a.Info("更新文章成功",
		zap.Any("article-id", req.ArticleID),
		zap.Any("publisher-id", publisherID),
		zap.Any("publisher-role", role),
	)

	response.Success(c, "文章更新成功！")
}

func (a *ArticleAPI) GetArchive(c *gin.Context) {
	ctx := a.publicContext(c)

	// 调用核心业务函数
	rep, err := a.Client.GetArchive(ctx, &articlerpc.GetArchiveRequest{})
	if err != nil {
		a.Error("获取文章归档：RPC 调用失败",
			zap.Any("rpc", "GetArchive"),
			zap.Any("error", err),
		)

		response.FailArchive(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Resp.Code != 0 {
		a.Error("获取文章归档：RPC 返回业务失败",
			zap.Any("rpc", "GetArchive"),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailArchive(c, rep.Resp.Message, errcode.InvalidParam, int(rep.Resp.Code))
		return
	}

	a.Info("获取文章归档成功")

	response.Archive(c, rep)
}

func (a *ArticleAPI) GetArticleList(c *gin.Context) {
	req := new(types.GetArticleListRequest)
	if err := c.ShouldBindQuery(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			a.Error("获取文章列表：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailArticleList(c, articleFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		a.Error("获取文章列表：参数校验失败",
			zap.Any("error", err),
		)

		response.FailArticleList(c, "请求失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	// 对于api层不需要鉴权的接口 也要将rpc服务凭证传入到metadata中
	ctx := a.publicContext(c)

	rep, err := a.Client.GetArticleList(ctx, &articlerpc.GetArticleListRequest{
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
		Category: req.Category,
		Tag:      req.Tag,
		Sort:     req.Sort,
	})
	if err != nil {
		a.Error("获取文章列表：RPC 调用失败",
			zap.Any("rpc", "GetArticleList"),
			zap.Any("page", req.Page),
			zap.Any("page-size", req.PageSize),
			zap.Any("error", err),
		)

		response.FailArticleList(c, "请求失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.GetResp() == nil {
		response.FailArticleList(c, "文章列表查询失败", errcode.InternalError, errcode.GetArticleListFail)
		return
	}

	if rep.Resp.Code != errcode.Success {
		a.Error("获取文章列表：RPC 返回业务失败",
			zap.Any("rpc", "GetArticleList"),
			zap.Any("page", req.Page),
			zap.Any("page-size", req.PageSize),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailArticleList(c, rep.Resp.Message, errcode.InvalidParam, int(rep.Resp.Code))
		return
	}

	a.Info("获取文章列表成功",
		zap.Any("page", req.Page),
		zap.Any("page-size", req.PageSize),
	)

	response.ArticleList(c, rep, "文章列表加载完成！")
}

func (a *ArticleAPI) GetUserLikeCollectArticleList(c *gin.Context) {
	req := new(types.GetUserLikeCollectListRequest)
	if err := c.ShouldBindQuery(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			a.Error("获取用户点赞或收藏文章列表：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailArticleList(c, articleFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		a.Error("获取用户点赞或收藏文章列表：参数校验失败",
			zap.Any("error", err),
		)

		response.FailArticleList(c, "请求失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := a.publicContext(c)

	rep, err := a.Client.GetUserLikeArticleList(ctx, &articlerpc.GetUserLikeCollectArticleListRequest{
		UserID:   req.UserID,
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
		Field:    req.Fields,
	})

	if err != nil {
		a.Error("获取用户点赞或收藏文章列表：RPC 调用失败",
			zap.Any("rpc", "GetUserLikeArticleList"),
			zap.Any("user-id", req.UserID),
			zap.Any("page", req.Page),
			zap.Any("page-size", req.PageSize),
			zap.Any("list-type", req.Fields),
			zap.Any("error", err),
		)

		response.FailArticleList(c, "请求失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Resp.Code != 0 {
		a.Error("获取用户点赞或收藏文章列表：RPC 返回业务失败",
			zap.Any("rpc", "GetUserLikeArticleList"),
			zap.Any("user-id", req.UserID),
			zap.Any("page", req.Page),
			zap.Any("page-size", req.PageSize),
			zap.Any("list-type", req.Fields),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailArticleList(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	a.Info("获取用户点赞或收藏文章列表成功",
		zap.Any("user-id", req.UserID),
		zap.Any("page", req.Page),
		zap.Any("page-size", req.PageSize),
		zap.Any("list-type", req.Fields),
	)

	response.ArticleList(c, rep, rep.Resp.Message)
}

func (a *ArticleAPI) GetUsersArticleList(c *gin.Context) {
	req := new(types.GetUsersArticleListRequest)
	if err := c.ShouldBindQuery(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			a.Error("获取用户文章列表：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailArticleList(c, articleFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		a.Error("获取用户文章列表：参数校验失败",
			zap.Any("error", err),
		)

		response.FailArticleList(c, "请求失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := a.publicContext(c)

	rep, err := a.Client.GetUserArticleList(ctx, &articlerpc.GetUserArticleListRequest{
		UserID:   req.UserID,
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
	})
	if err != nil {
		a.Error("获取用户文章列表：RPC 调用失败",
			zap.Any("rpc", "GetUserArticleList"),
			zap.Any("user-id", req.UserID),
			zap.Any("page", req.Page),
			zap.Any("page-size", req.PageSize),
			zap.Any("error", err),
		)

		response.FailArticleList(c, "请求失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Resp.Code != 0 {
		a.Error("获取用户文章列表：RPC 返回业务失败",
			zap.Any("rpc", "GetUserArticleList"),
			zap.Any("user-id", req.UserID),
			zap.Any("page", req.Page),
			zap.Any("page-size", req.PageSize),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailArticleList(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	a.Info("获取用户文章列表成功",
		zap.Any("user-id", req.UserID),
		zap.Any("page", req.Page),
		zap.Any("page-size", req.PageSize),
	)

	response.ArticleList(c, rep, rep.Resp.Message)
}

func (a *ArticleAPI) SearchArticle(c *gin.Context) {
	req := new(types.SearchArticleRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			a.Error("搜索文章：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailSearchArticle(c, articleFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		a.Error("搜索文章：参数校验失败",
			zap.Any("error", err),
		)

		response.FailSearchArticle(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	// 对于api层不需要鉴权的接口 也要将rpc服务凭证传入到metadata中
	ctx := a.publicContext(c)

	rep, err := a.Client.SearchArticle(ctx, &articlerpc.SearchArticleRequest{
		Query:    req.Query,
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
		Category: req.Category,
		Tag:      req.Tag,
		Sort:     req.Sort,
	})
	if err != nil {
		a.Error("搜索文章：RPC 调用失败",
			zap.Any("rpc", "SearchArticle"),
			zap.Any("page", req.Page),
			zap.Any("page-size", req.PageSize),
			zap.Any("error", err),
		)

		response.FailSearchArticle(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.GetResp() == nil {
		response.FailSearchArticle(c, "文章列表查询失败", errcode.InternalError, errcode.GetArticleListFail)
		return
	}

	if rep.Resp.Code != errcode.Success {
		a.Error("搜索文章：RPC 返回业务失败",
			zap.Any("rpc", "SearchArticle"),
			zap.Any("page", req.Page),
			zap.Any("page-size", req.PageSize),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailSearchArticle(c, rep.Resp.Message, errcode.InvalidParam, int(rep.Resp.Code))
		return
	}

	a.Info("搜索文章成功",
		zap.Any("page", req.Page),
		zap.Any("page-size", req.PageSize),
	)

	response.SearchArticle(c, rep)
}

func (a *ArticleAPI) GetArticleDetail(c *gin.Context) {
	req := new(types.GetArticleDetailRequest)
	if err := c.ShouldBindUri(req); err != nil {
		response.BadRequest(c)
		return
	}

	skipView := c.Query("t") == "edit"

	if err := check.Struct(req); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) && len(errs) > 0 {
			a.Error("获取文章详情：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailArticleDetail(c, articleFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		a.Error("获取文章详情：参数校验失败",
			zap.Any("error", err),
		)

		response.FailArticleDetail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	// 对于api层不需要鉴权的接口 也要将rpc服务凭证传入到metadata中
	ctx := a.optionalContext(c)

	rep, err := a.Client.GetArticleDetail(ctx, &articlerpc.GetArticleDetailRequest{
		ArticleID: req.ArticleID,
		SkipView:  skipView,
	})
	if err != nil {
		a.Error("获取文章详情：RPC 调用失败",
			zap.Any("rpc", "GetArticleDetail"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("error", err),
		)

		response.FailArticleDetail(c, "服务错误："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.GetResp() == nil {
		response.FailArticleDetail(c, "文章加载失败", errcode.InternalError, errcode.GetArticleInfoFail)
		return
	}

	if rep.Resp.Code != errcode.Success {
		a.Error("获取文章详情：RPC 返回业务失败",
			zap.Any("rpc", "GetArticleDetail"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailArticleDetail(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	if rep.GetA() == nil {
		response.FailArticleDetail(c, "文章加载失败", errcode.InternalError, errcode.GetArticleInfoFail)
		return
	}

	a.Info("获取文章详情成功",
		zap.Any("article-id", req.ArticleID),
	)

	response.ArticleDetail(c, rep)
}
