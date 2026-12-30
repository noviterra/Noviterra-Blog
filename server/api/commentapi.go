package api

import (
	"context"

	types "Noviterra/server/api/dto/comment"
	"Noviterra/server/api/response"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/comment/types/commentrpc"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/status"
)

type CommentAPI struct {
	Base
	Client commentrpc.CommentServiceClient
}

func (cm *CommentAPI) GetCommentAdminList(c *gin.Context) {
	req := new(types.GetCommentAdminListRequest)
	if err := c.ShouldBindQuery(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		message := "分页参数无效"
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			message = commentFields[errs[0].Field()] + "格式错误！"
		}

		response.FailCommentAdminList(c, message, errcode.InvalidParam, errcode.GetCommentAdminListFail)
		return
	}

	userID := cm.CtxData.GetUserIDFromContext(c.Request.Context())
	if userID == "" {
		response.FailCommentAdminList(c, "请先登录账号", errcode.Unauthorized, errcode.GetCommentAdminListFail)
		return
	}

	ctx := cm.userContext(c, userID)

	rep, err := cm.Client.GetCommentAdminList(ctx, &commentrpc.GetCommentAdminListRequest{
		Page:     int32(req.Page),
		PageSize: int32(req.PageSize),
	})
	if err != nil {
		cm.Error("后台读取评论列表：RPC 调用失败",
			zap.Any("rpc", "GetCommentAdminList"),
			zap.Any("page", req.Page),
			zap.Any("page-size", req.PageSize),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailCommentAdminList(c, "评论列表加载失败", errcode.InternalError, errcode.GetCommentAdminListFail)
		return
	}

	state := rep.GetResp()
	if state == nil || state.GetCode() != errcode.Success {
		cm.Error("后台读取评论列表：RPC 返回业务失败",
			zap.Any("code", state.GetCode()),
			zap.Any("status", state.GetStatus()),
		)

		response.CommentAdminList(c, rep)
		return
	}

	cm.Info("后台读取评论列表成功",
		zap.Any("page", req.Page),
		zap.Any("page-size", req.PageSize),
		zap.Any("total", rep.GetTotalCount()),
	)

	response.CommentAdminList(c, rep)
}

func (cm *CommentAPI) DeleteComment(c *gin.Context) {
	req := new(types.DeleteCommentRequest)
	if err := c.ShouldBindUri(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			response.Fail(
				c,
				commentFields[errs[0].Field()]+"格式错误！",
				errcode.InvalidParam,
				errcode.DeleteCommentFail,
			)
			return
		}

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.DeleteCommentFail)
		return
	}

	userID := cm.CtxData.GetUserIDFromContext(c.Request.Context())
	if userID == "" {
		response.Fail(c, "请先登录账号", errcode.Unauthorized, errcode.DeleteCommentFail)
		return
	}

	ctx := cm.userContext(c, userID)

	rep, err := cm.Client.DeleteComment(ctx, &commentrpc.DeleteCommentRequest{
		CommentID: req.ID,
	})
	if err != nil {
		cm.Error("后台删除评论：RPC 调用失败",
			zap.Any("rpc", "DeleteComment"),
			zap.Any("comment-id", req.ID),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.Fail(c, "评论删除失败", errcode.InternalError, errcode.DeleteCommentFail)
		return
	}

	if rep == nil || rep.GetStatus() == 0 {
		cm.Error("后台删除评论：RPC 响应为空或状态无效",
			zap.Any("comment-id", req.ID),
		)

		response.Fail(c, "评论删除失败", errcode.InternalError, errcode.DeleteCommentFail)
		return
	}

	if rep.GetCode() != errcode.Success {
		cm.Error("后台删除评论：RPC 返回业务失败",
			zap.Any("comment-id", req.ID),
			zap.Any("code", rep.GetCode()),
			zap.Any("status", rep.GetStatus()),
		)

		response.Fail(
			c,
			rep.GetMessage(),
			int(rep.GetStatus()),
			int(rep.GetCode()),
		)
		return
	}

	cm.Info("后台删除评论成功", zap.Any("comment-id", req.ID))

	response.Success(c, rep.GetMessage())
}

func (cm *CommentAPI) CollectArticle(c *gin.Context) {
	req := new(types.CollectArticleRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			cm.Error("处理文章收藏：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, commentFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		cm.Error("处理文章收藏：参数校验失败",
			zap.Any("error", err),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InternalError, errcode.Failed)
		return
	}

	// 上下文获取用户ID
	id := cm.CtxData.GetUserIDFromContext(c.Request.Context())
	if id == "" {
		cm.Error("处理文章收藏：身份校验失败",
			zap.Any("article-id", req.ArticleID),
		)

		response.Fail(c, "信息校验失败！", errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := cm.userContext(c, id)

	rep, err := cm.Client.CollectArticle(ctx, &commentrpc.CollectArticleRequest{
		ArticleID:  req.ArticleID,
		Action:     req.Action,
		OperatorID: id,
	})
	if err != nil {
		cm.Error("处理文章收藏：RPC 调用失败",
			zap.Any("rpc", "CollectArticle"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("user-id", id),
			zap.Any("action", req.Action),
			zap.Any("error", err),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		cm.Error("处理文章收藏：RPC 返回业务失败",
			zap.Any("rpc", "CollectArticle"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("user-id", id),
			zap.Any("action", req.Action),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, int(rep.Status), int(rep.Code))
		return
	}

	cm.Info("文章收藏操作成功",
		zap.Any("article-id", req.ArticleID),
		zap.Any("user-id", id),
		zap.Any("action", req.Action),
	)

	response.Success(c, rep.Message)
}

func (cm *CommentAPI) LikeArticle(c *gin.Context) {
	req := new(types.LikeArticleRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			cm.Error("处理文章点赞：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, commentFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		cm.Error("处理文章点赞：参数校验失败",
			zap.Any("error", err),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InternalError, errcode.Failed)
		return
	}

	// 获取用户ID
	id := cm.CtxData.GetUserIDFromContext(c.Request.Context())
	if id == "" {
		cm.Error("处理文章点赞：身份校验失败",
			zap.Any("article-id", req.ArticleID),
		)

		response.Fail(c, "信息校验失败！", errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := cm.userContext(c, id)

	rep, err := cm.Client.LikeArticle(ctx, &commentrpc.LikeArticleRequest{
		ArticleID:  req.ArticleID,
		Action:     req.Action,
		OperatorID: id,
	})
	if err != nil {
		cm.Error("处理文章点赞：RPC 调用失败",
			zap.Any("rpc", "LikeArticle"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("user-id", id),
			zap.Any("action", req.Action),
			zap.Any("error", err),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InternalError, errcode.Failed)
		return
	}

	if rep.Code != 0 {
		cm.Error("处理文章点赞：RPC 返回业务失败",
			zap.Any("rpc", "LikeArticle"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("user-id", id),
			zap.Any("action", req.Action),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, int(rep.Status), int(rep.Code))
		return
	}

	cm.Info("文章点赞操作成功",
		zap.Any("article-id", req.ArticleID),
		zap.Any("user-id", id),
		zap.Any("action", req.Action),
	)

	response.Success(c, rep.Message)
}

func (cm *CommentAPI) CommentArticle(c *gin.Context) {
	req := new(types.CommentArticleRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			cm.Error("发表评论：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, commentFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		cm.Error("发表评论：参数校验失败",
			zap.Any("error", err),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	// 身份校验
	id := cm.CtxData.GetUserIDFromContext(c.Request.Context())
	if id == "" {
		cm.Error("发表评论：身份校验失败")

		response.Fail(c, "信息校验失败！", errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := cm.userContext(c, id)

	rep, err := cm.Client.CreateComment(ctx, &commentrpc.CommentRequest{
		Address:   req.Comment.Address,
		ParentID:  req.Comment.ParentID,
		SpeakerID: id,
		Content:   req.Comment.Content,
	})
	if err != nil {
		cm.Error("发表评论：RPC 调用失败",
			zap.Any("rpc", "CreateComment"),
			zap.Any("user-id", id),
			zap.Any("address", req.Comment.Address),
			zap.Any("parent-id", req.Comment.ParentID),
			zap.Any("error", err),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Resp.Code != 0 {
		cm.Error("发表评论：RPC 返回业务失败",
			zap.Any("rpc", "CreateComment"),
			zap.Any("user-id", id),
			zap.Any("address", req.Comment.Address),
			zap.Any("parent-id", req.Comment.ParentID),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.Fail(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	cm.Info("发表评论成功",
		zap.Any("user-id", id),
		zap.Any("address", req.Comment.Address),
		zap.Any("parent-id", req.Comment.ParentID),
	)

	response.Success(c, rep.Resp.Message)
}

func (cm *CommentAPI) GetArticleInteraction(c *gin.Context) {
	req := new(types.GetArticleInteractionRequest)
	if err := c.ShouldBindUri(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		response.BadRequest(c)
		return
	}

	userID := cm.CtxData.GetUserIDFromContext(c.Request.Context())

	authenticated := userID != ""
	ctx := cm.optionalContext(c)

	rep, err := cm.Client.GetArticleInteraction(ctx, &commentrpc.GetArticleInteractionRequest{
		ArticleID: req.ArticleID,
	})
	if err != nil {
		cm.Error("获取文章互动信息：RPC 调用失败",
			zap.Any("rpc", "GetArticleInteraction"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("authenticated", authenticated),
			zap.Any("grpc-code", status.Code(err).String()),
			zap.Any("error", err),
		)

		response.FailArticleInteraction(c, err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Resp.Code != errcode.Success {
		cm.Error("获取文章互动信息：RPC 返回业务失败",
			zap.Any("rpc", "GetArticleInteraction"),
			zap.Any("article-id", req.ArticleID),
			zap.Any("authenticated", authenticated),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
			zap.Any("message", rep.Resp.Message),
		)

		response.FailArticleInteraction(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	interaction := rep.GetArticleInteraction()
	cm.Info("获取文章互动信息成功",
		zap.Any("article-id", req.ArticleID),
		zap.Any("authenticated", authenticated),
		zap.Any("liked", interaction.GetLiked()),
		zap.Any("collected", interaction.GetCollected()),
		zap.Any("like-count", interaction.GetLikeCount()),
		zap.Any("collect-count", interaction.GetCollectCount()),
		zap.Any("view-count", interaction.GetViewCount()),
		zap.Any("data-err", interaction.GetErr()),
	)

	response.ArticleInteraction(c, rep)
}

func (cm *CommentAPI) GetArticleListInteraction(c *gin.Context) {
	req := new(types.GetArticleListInteractionRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	articleCount := 0
	if req != nil {
		articleCount = len(req.ArticleIDs)
	}

	if err := check.Struct(req); err != nil {
		cm.Error("获取文章列表互动信息：参数校验失败",
			zap.Any("article-count", articleCount),
			zap.Any("error", err),
		)

		response.FailArticleListInteraction(
			c,
			err.Error(),
			errcode.InvalidParam,
			errcode.GetArticleInteractionFail,
		)
		return
	}

	userID := cm.CtxData.GetUserIDFromContext(c.Request.Context())
	authenticated := userID != ""
	ctx := cm.optionalContext(c)

	rep, err := cm.Client.GetArticleListInteraction(ctx, &commentrpc.GetArticleListInteractionRequest{
		ArticleIDs: req.ArticleIDs,
	})

	if err != nil {
		cm.Error("获取文章列表互动信息：RPC 调用失败",
			zap.Any("rpc", "GetArticleListInteraction"),
			zap.Any("article-count", articleCount),
			zap.Any("authenticated", authenticated),
			zap.Any("error", err),
		)

		response.FailArticleListInteraction(c, err.Error(), errcode.InvalidParam, errcode.InvalidParam)
		return
	}

	if rep.Resp.Code != errcode.Success {
		cm.Error("获取文章列表互动信息：RPC 返回业务失败",
			zap.Any("rpc", "GetArticleListInteraction"),
			zap.Any("article-count", articleCount),
			zap.Any("authenticated", authenticated),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
			zap.Any("message", rep.Resp.Message),
		)

		response.FailArticleListInteraction(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	failedCount := 0
	for _, articleInteraction := range rep.ArticleInteractions {
		if articleInteraction.Err {
			failedCount++
		}
	}

	cm.Info("获取文章列表互动信息成功",
		zap.Any("article-count", articleCount),
		zap.Any("result-count", len(rep.ArticleInteractions)),
		zap.Any("failed-count", failedCount),
		zap.Any("authenticated", authenticated),
	)

	response.ArticleListInteraction(c, rep)
}

func (cm *CommentAPI) GetTopComment(c *gin.Context) {
	req := new(types.GetTopCommentRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			cm.Error("获取顶层评论：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailTopComment(c, commentFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		cm.Error("获取顶层评论：参数校验失败",
			zap.Any("error", err),
		)

		response.FailTopComment(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	var ctx context.Context
	// 校验是否登录
	loginStatus := cm.CtxData.GetUserLoginStatus(c.Request.Context())
	id := cm.CtxData.GetUserIDFromContext(c.Request.Context())
	if id == "" || loginStatus == false {
		ctx = cm.publicContext(c)
	} else {
		ctx = cm.userContext(c, id)
	}

	rep, err := cm.Client.GetTopComment(ctx, &commentrpc.GetTopCommentRequest{
		Address: req.Address,
	})
	if err != nil {
		cm.Error("获取顶层评论：RPC 调用失败",
			zap.Any("rpc", "GetTopComment"),
			zap.Any("authenticated", id != "" && loginStatus),
			zap.Any("error", err),
		)

		response.FailTopComment(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Resp.Code != 0 {
		cm.Error("获取顶层评论：RPC 返回业务失败",
			zap.Any("rpc", "GetTopComment"),
			zap.Any("authenticated", id != "" && loginStatus),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailTopComment(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	cm.Info("获取顶层评论成功",
		zap.Any("authenticated", id != "" && loginStatus),
	)

	response.TopComment(c, rep)
}

func (cm *CommentAPI) GetTreeComment(c *gin.Context) {
	req := new(types.GetTreeCommentRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			cm.Error("获取评论树：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailTreeComment(c, commentFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		cm.Error("获取评论树：参数校验失败",
			zap.Any("error", err),
		)

		response.FailTreeComment(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	var ctx context.Context
	// 获取用户登录状态
	id := cm.CtxData.GetUserIDFromContext(c.Request.Context())
	loginStatus := cm.CtxData.GetUserLoginStatus(c.Request.Context())
	if id == "" || !loginStatus {
		ctx = cm.publicContext(c)
	} else {
		ctx = cm.userContext(c, id)
	}

	rep, err := cm.Client.GetTreeComment(ctx, &commentrpc.GetTreeCommentRequest{
		CommentID: req.CommentID,
	})
	if err != nil {
		cm.Error("获取评论树：RPC 调用失败",
			zap.Any("rpc", "GetTreeComment"),
			zap.Any("comment-id", req.CommentID),
			zap.Any("authenticated", id != "" && loginStatus),
			zap.Any("error", err),
		)

		response.FailTreeComment(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.Resp.Code != 0 {
		cm.Error("获取评论树：RPC 返回业务失败",
			zap.Any("rpc", "GetTreeComment"),
			zap.Any("comment-id", req.CommentID),
			zap.Any("authenticated", id != "" && loginStatus),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.FailTreeComment(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	cm.Info("获取评论树成功",
		zap.Any("comment-id", req.CommentID),
		zap.Any("authenticated", id != "" && loginStatus),
	)

	response.TreeComment(c, rep)
}
