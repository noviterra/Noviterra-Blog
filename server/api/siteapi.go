package api

import (
	"strings"

	types "Noviterra/server/api/dto/site"
	"Noviterra/server/api/response"
	"Noviterra/server/pkg/shared/errcode"
	"Noviterra/server/rpc/site/types/siterpc"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/status"
)

type SiteAPI struct {
	Base
	Client siterpc.SiteServiceClient
}

func (s *SiteAPI) AccessDashboard(c *gin.Context) {
	// 上下文中获取用户ID
	applicantID := s.CtxData.GetUserIDFromContext(c.Request.Context())
	if applicantID == "" {
		s.Error("访问后台：上下文中用户ID为空，身份校验失败")

		response.Fail(c, "请先登录账号！", errcode.InvalidParam, errcode.Failed)
		return
	}

	// 服务凭证与用户信息注入到metadata消息中
	ctx := s.userContext(c, applicantID)

	rep, err := s.Client.AccessDashboard(ctx, &siterpc.AccessDashboardRequest{})
	if err != nil {
		s.Error("访问后台：RPC 调用失败",
			zap.Any("rpc", "AccessDashboard"),
			zap.Any("applicant-id", applicantID),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.GetStatus() == 0 {
		s.Error("访问后台：RPC 响应不完整",
			zap.Any("rpc", "AccessDashboard"),
			zap.Any("applicant-id", applicantID),
		)

		response.Fail(c, "站点服务暂不可用", errcode.InternalError, errcode.Failed)
		return
	}

	if rep.GetCode() != errcode.Success {
		s.Error("访问后台：RPC 返回业务失败",
			zap.Any("rpc", "AccessDashboard"),
			zap.Any("applicant-id", applicantID),
			zap.Any("code", rep.GetCode()),
			zap.Any("status", rep.GetStatus()),
		)

		response.Fail(c, rep.GetMessage(), int(rep.GetStatus()), int(rep.GetCode()))
		return
	}

	s.Info("进入后台成功",
		zap.Any("applicant-id", applicantID),
	)

	response.Success(c, "成功进入后台！")
}

func (s *SiteAPI) ApproveFriendLink(c *gin.Context) {
	req := new(types.FriendLinkIDRequest)
	if err := c.ShouldBindUri(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		response.BadRequest(c)
		return
	}

	ctx := s.userContext(c, s.CtxData.GetUserIDFromContext(c.Request.Context()))

	rep, err := s.Client.ApproveFriendLink(ctx, &siterpc.FriendLinkIDRequest{
		ID: req.ID,
	})
	if err != nil {
		s.Error("审核友链：RPC 调用失败或响应不完整",
			zap.Any("rpc", "ApproveFriendLink"),
			zap.Any("friend-link-id", req.ID),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.Fail(c, err.Error(), errcode.InternalError, errcode.SiteFriendLinkModerationFail)
		return
	}

	if rep.Resp.Code != errcode.Success {
		s.Error("审核友链：RPC 返回业务失败",
			zap.Any("rpc", "ApproveFriendLink"),
			zap.Any("friend-link-id", req.ID),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.Fail(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	response.Success(c, rep.Resp.Message)
}

func (s *SiteAPI) DeleteFriendLink(c *gin.Context) {
	req := new(types.FriendLinkIDRequest)
	if err := c.ShouldBindUri(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		response.BadRequest(c)
		return
	}

	ctx := s.userContext(c, s.CtxData.GetUserIDFromContext(c.Request.Context()))

	rep, err := s.Client.DeleteFriendLink(ctx, &siterpc.FriendLinkIDRequest{
		ID: req.ID,
	})
	if err != nil {
		s.Error("删除友链：RPC 调用失败或响应不完整",
			zap.Any("rpc", "DeleteFriendLink"),
			zap.Any("friend-link-id", req.ID),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.Fail(c, "站点服务暂不可用", errcode.InternalError, errcode.SiteFriendLinkModerationFail)
		return
	}

	if rep.Resp.Code != errcode.Success {
		s.Error("删除友链：RPC 返回业务失败",
			zap.Any("rpc", "DeleteFriendLink"),
			zap.Any("friend-link-id", req.ID),
			zap.Any("code", rep.Resp.Code),
			zap.Any("status", rep.Resp.Status),
		)

		response.Fail(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	response.Success(c, rep.Resp.Message)
}

func (s *SiteAPI) GetFriendLinkAdminList(c *gin.Context) {
	ctx := s.userContext(c, s.CtxData.GetUserIDFromContext(c.Request.Context()))

	rep, err := s.Client.GetFriendLinkAdminList(ctx, &siterpc.GetFriendLinkListRequest{})
	if err != nil || rep.GetResp() == nil {
		s.Error("后台读取友链列表：RPC 调用失败或响应不完整",
			zap.Any("rpc", "GetFriendLinkAdminList"),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailFriendLinkAdminList(c, "友链列表加载失败", errcode.InternalError, errcode.GetSiteFriendLinkListFail)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		s.Error("后台读取友链列表：RPC 返回业务失败",
			zap.Any("rpc", "GetFriendLinkAdminList"),
			zap.Any("code", rep.GetResp().GetCode()),
			zap.Any("status", rep.GetResp().GetStatus()),
		)

		response.FailFriendLinkAdminList(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	s.Info("后台读取友链列表成功",
		zap.Any("link-count", len(rep.GetFriendLinks())),
	)

	response.FriendLinkAdminList(c, rep, "友链列表加载成功")
}

func (s *SiteAPI) ApplyFriendLink(c *gin.Context) {
	// logo图片改由file服务上传 申请请求仅携带返回的文件名
	req := new(types.FriendLinkRequest)
	if err := c.ShouldBind(req); err != nil {
		s.Logger.Debug("申请友链：参数解析失败",
			zap.Any("code", errcode.SiteFriendLinkInvalid),
		)

		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			s.Error("申请友链：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.Fail(c, siteFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		s.Error("申请友链：参数校验失败")

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	applicant := s.CtxData.GetUserIDFromContext(c.Request.Context())
	if applicant == "" {
		s.Error("申请友链：身份校验失败")

		response.Fail(c, "请先登录账号！", errcode.InvalidParam, errcode.Failed)
		return
	}

	// 服务凭证与用户信息注入到metadata消息中
	ctx := s.userContext(c, applicant)

	rep, err := s.Client.ApplyFriendLink(ctx, &siterpc.FriendLinkRequest{
		RequestInfo: &siterpc.FriendLink{
			Link:            req.Link,
			LinkName:        req.LinkName,
			SelfInformation: req.SelfInformation,
			LinkLogo:        req.LinkLogo,
		},
		Email: strings.TrimSpace(req.Email),
	})
	if err != nil {
		s.Error("申请友链：RPC 调用失败",
			zap.Any("rpc", "ApplyFriendLink"),
			zap.Any("applicant-id", applicant),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.Fail(c, "服务失败："+err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep.GetStatus() == 0 {
		response.Fail(c, "友链申请失败", errcode.InternalError, errcode.SiteFriendLinkApplyFail)
		return
	}

	if rep.Code != errcode.Success {
		s.Error("申请友链：RPC 返回业务失败",
			zap.Any("rpc", "ApplyFriendLink"),
			zap.Any("applicant-id", applicant),
			zap.Any("code", rep.Code),
			zap.Any("status", rep.Status),
		)

		response.Fail(c, rep.Message, int(rep.Status), int(rep.Code))
		return
	}

	s.Info("友链申请提交成功",
		zap.Any("applicant-id", applicant),
		zap.Any("logo", req.LinkLogo),
	)

	response.Success(c, rep.Message)
}

func (s *SiteAPI) GetPendingFriendLinks(c *gin.Context) {
	ctx := s.userContext(c, s.CtxData.GetUserIDFromContext(c.Request.Context()))

	rep, err := s.Client.GetPendingFriendLinks(ctx, &siterpc.GetFriendLinkListRequest{})
	if err != nil || rep.GetResp() == nil {
		s.Error("读取待审核友链：RPC 调用失败或响应不完整",
			zap.Any("rpc", "GetPendingFriendLinks"),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailFriendLinkAdminList(c, "待审核友链加载失败", errcode.InternalError, errcode.GetSiteFriendLinkListFail)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		s.Error("读取待审核友链：RPC 返回业务失败",
			zap.Any("rpc", "GetPendingFriendLinks"),
			zap.Any("code", rep.GetResp().GetCode()),
			zap.Any("status", rep.GetResp().GetStatus()),
		)

		response.FailFriendLinkAdminList(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	s.Info("读取待审核友链成功",
		zap.Any("link-count", len(rep.GetFriendLinks())),
	)

	response.FriendLinkAdminList(c, rep, "待审核友链加载成功")
}

func (s *SiteAPI) SubscribeNoviterra(c *gin.Context) {
	req := new(types.SubscribeNoviterraRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if validateErr := check.Struct(req); validateErr != nil {
		s.Debug("订阅站点通知：参数校验失败",
			zap.Any("error", validateErr),
		)

		response.FailSubscription(c, "邮箱格式无效", errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
		return
	}

	ctx := s.userContext(c, s.CtxData.GetUserIDFromContext(c.Request.Context()))

	rep, err := s.Client.SubscribeNoviterra(ctx, &siterpc.SubscriptionRequest{
		Email: req.Email,
	})
	if err != nil || rep.GetResp() == nil {
		s.Error("订阅站点通知：RPC 调用失败或响应不完整",
			zap.Any("rpc", "SubscribeNoviterra"),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailSubscription(c, "站点服务暂不可用", errcode.InternalError, errcode.SiteSubscriptionFail)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		s.Error("订阅站点通知：RPC 返回业务失败",
			zap.Any("rpc", "SubscribeNoviterra"),
			zap.Any("code", rep.GetResp().GetCode()),
			zap.Any("status", rep.GetResp().GetStatus()),
		)

		response.FailSubscription(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	s.Info("订阅站点通知成功",
		zap.Any("changed", rep.GetChanged()),
	)

	response.Subscription(c, rep)
}

func (s *SiteAPI) GetSubscriptionStatus(c *gin.Context) {
	userID := s.CtxData.GetUserIDFromContext(c.Request.Context())
	if userID == "" {
		s.Error("查询站点订阅状态：身份校验失败")

		response.FailSubscriptionStatus(c, "请先登录账号", errcode.Unauthorized, errcode.SiteSubscriptionInvalid)
		return
	}

	ctx := s.userContext(c, userID)

	rep, err := s.Client.GetSubscriptionStatus(ctx, &siterpc.GetSubscriptionStatusRequest{})
	if err != nil || rep.GetResp() == nil {
		s.Error("查询站点订阅状态：RPC 调用失败或响应不完整",
			zap.Any("rpc", "GetSubscriptionStatus"),
			zap.Any("user-id", userID),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailSubscriptionStatus(c, "站点服务暂不可用", errcode.InternalError, errcode.SiteSubscriptionFail)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		s.Error("查询站点订阅状态：RPC 返回业务失败",
			zap.Any("rpc", "GetSubscriptionStatus"),
			zap.Any("user-id", userID),
			zap.Any("status", rep.GetResp().GetStatus()),
			zap.Any("code", rep.GetResp().GetCode()),
		)

		response.FailSubscriptionStatus(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	s.Info("查询站点订阅状态成功",
		zap.Any("user-id", userID),
		zap.Any("subscribed", rep.GetSubscribed()),
	)

	response.SubscriptionStatus(c, rep)
}

func (s *SiteAPI) UnsubscribeNoviterra(c *gin.Context) {
	req := new(types.SubscribeNoviterraRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if validateErr := check.Struct(req); validateErr != nil {
		s.Debug("退订站点通知：参数校验失败",
			zap.Any("error", validateErr),
		)

		response.FailSubscription(c, "邮箱格式无效", errcode.InvalidParam, errcode.SiteSubscriptionInvalid)
		return
	}

	ctx := s.userContext(c, s.CtxData.GetUserIDFromContext(c.Request.Context()))

	rep, err := s.Client.UnsubscribeNoviterra(ctx, &siterpc.SubscriptionRequest{
		Email: req.Email,
	})
	if err != nil || rep.GetResp() == nil {
		s.Error("退订站点通知：RPC 调用失败或响应不完整",
			zap.Any("rpc", "UnsubscribeNoviterra"),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailSubscription(c, "站点服务暂不可用", errcode.InternalError, errcode.SiteSubscriptionFail)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		s.Error("退订站点通知：RPC 返回业务失败",
			zap.Any("rpc", "UnsubscribeNoviterra"),
			zap.Any("code", rep.GetResp().GetCode()),
			zap.Any("status", rep.GetResp().GetStatus()),
		)

		response.FailSubscription(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	s.Info("退订站点通知成功",
		zap.Any("changed", rep.GetChanged()),
	)

	response.Subscription(c, rep)
}

func (s *SiteAPI) GetFriendLinkList(c *gin.Context) {
	// 公开接口 传入服务凭证与跳过令牌 不携带用户身份
	ctx := s.publicContext(c)

	rep, err := s.Client.GetFriendLinkList(ctx, &siterpc.GetFriendLinkListRequest{})
	if err != nil || rep.GetResp() == nil {
		s.Error("读取友链列表：RPC 调用失败或响应不完整",
			zap.Any("rpc", "GetFriendLinkList"),
			zap.Any("grpc-code", status.Code(err).String()),
		)

		response.FailFriendLink(c, "友链列表查询失败", errcode.InternalError, errcode.GetSiteFriendLinkListFail)
		return
	}

	if rep.GetResp().GetCode() != errcode.Success {
		s.Error("读取友链列表：RPC 返回业务失败",
			zap.Any("rpc", "GetFriendLinkList"),
			zap.Any("code", rep.GetResp().GetCode()),
			zap.Any("status", rep.GetResp().GetStatus()),
		)

		response.FailFriendLink(
			c,
			rep.GetResp().GetMessage(),
			int(rep.GetResp().GetStatus()),
			int(rep.GetResp().GetCode()),
		)
		return
	}

	s.Info("友链列表获取成功",
		zap.Any("link-count", len(rep.GetFriendLinks())),
	)

	response.FriendLink(c, rep)
}

func (s *SiteAPI) GetAboutData(c *gin.Context) {
	req := new(types.GetAboutDataRequest)
	if err := c.ShouldBind(req); err != nil {
		response.BadRequest(c)
		return
	}

	if err := check.Struct(req); err != nil {
		if errs, ok := err.(validator.ValidationErrors); ok && len(errs) > 0 {
			s.Error("获取关于数据：参数校验失败",
				zap.Any("field", errs[0].Field()),
				zap.Any("rule", errs[0].Tag()),
			)

			response.FailAboutData(c, siteFields[errs[0].Field()]+"格式错误！", errcode.InvalidParam, errcode.Failed)
			return
		}

		s.Error("获取关于数据：参数校验失败")

		response.FailAboutData(c, err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	ctx := s.publicContext(c)

	rep, err := s.Client.GetAboutData(ctx, &siterpc.AboutRequest{
		Field: req.Field,
	})
	if err != nil {
		s.Error("返回关于数据：RPC 返回业务失败",
			zap.Any("rpc", "GetAboutData"),
			zap.Any("field", req.Field),
			zap.Any("error", err),
		)

		response.FailAboutData(c, err.Error(), errcode.InvalidParam, errcode.Failed)
		return
	}

	if rep == nil || rep.Resp == nil {
		s.Error("返回关于数据：RPC 响应为空", zap.Any("field", req.Field))

		response.FailAboutData(c, "站点服务未返回数据", errcode.InternalError, errcode.ServerFailure)
		return
	}

	if rep.Resp.Code != errcode.Success {
		s.Error("返回关于数据：RPC 返回业务失败",
			zap.Any("rpc", "GetAboutData"),
			zap.Any("field", req.Field),
			zap.Any("message", rep.Resp.Message),
			zap.Any("status", rep.Resp.Status),
			zap.Any("code", rep.Resp.Code),
		)

		response.FailAboutData(c, rep.Resp.Message, int(rep.Resp.Status), int(rep.Resp.Code))
		return
	}

	if rep.AboutData == nil {
		s.Error("返回关于数据：RPC 数据体为空", zap.Any("field", req.Field))

		response.FailAboutData(c, "站点服务未返回内容", errcode.InternalError, errcode.ServerFailure)
		return
	}

	s.Info("关于数据返回成功！",
		zap.Any("field", req.Field),
	)

	response.AboutData(c, rep)
}
