package router

import (
	"Noviterra/server/api"
	"Noviterra/server/internal/gateway"
	"Noviterra/server/internal/settings"

	"github.com/gin-gonic/gin"
)

func New(c settings.Endpoint, handlers *api.Handlers, auth api.Auth) *gin.Engine {
	r := gateway.Router(c)
	Register(r, handlers, auth)

	return r
}

func Register(r *gin.Engine, api *api.Handlers, auth api.Auth) {
	r.POST("/api/identity/forgetpassword", api.IdentityAPI.ForgetPassword)
	r.POST("/api/identity/login/email", api.IdentityAPI.LoginByEmail)
	r.POST("/api/identity/login/id", api.IdentityAPI.LoginByID)
	r.POST("/api/identity/logout", api.IdentityAPI.Logout)
	r.POST("/api/identity/logout/all", api.IdentityAPI.LogoutAll)
	r.POST("/api/identity/register", api.IdentityAPI.Register)
	r.POST("/api/identity/server/refreshaccesstoken", api.IdentityAPI.RefreshAccessToken)

	r.DELETE("/api/notice/message/:id", auth.Required, api.NoticeAPI.DeleteNotice)
	r.GET("/api/notice/message/admin/list", auth.Required, api.NoticeAPI.GetAllNotice)
	r.POST("/api/notice/message/publish", auth.Required, api.NoticeAPI.PublishNotice)
	r.POST("/api/notice/email/verificationcode", api.NoticeAPI.SendVerificationCode)
	r.GET("/api/notice/message/list", api.NoticeAPI.GetNotice)

	r.GET("/api/user/batchinfo", auth.Required, api.UserAPI.BatchGetUserInfo)
	r.POST("/api/user/blackusers", auth.Required, api.UserAPI.BlacklistUser)
	r.POST("/api/user/changepassword/email", auth.Required, api.UserAPI.ChangePasswordByEmail)
	r.POST("/api/user/changepassword/id", auth.Required, api.UserAPI.ChangePasswordByID)
	r.GET("/api/user/info", auth.Required, api.UserAPI.GetUserInfo)
	r.POST("/api/user/unblackusers", auth.Required, api.UserAPI.UnblacklistUser)
	r.POST("/api/user/updateinfo", auth.Required, api.UserAPI.UpdateUserInfo)
	r.GET("/api/user/host", api.UserAPI.GetServerOwner)
	r.GET("/api/user/profile/:id", api.UserAPI.GetPublicUserInfo)

	r.POST("/api/article/delete", auth.Required, api.ArticleAPI.DeleteArticle)
	r.POST("/api/article/publish", auth.Required, api.ArticleAPI.PublishArticle)
	r.POST("/api/article/update/article", auth.Required, api.ArticleAPI.UpdateArticle)
	r.GET("/api/article/archive", api.ArticleAPI.GetArchive)
	r.GET("/api/article/list", api.ArticleAPI.GetArticleList)
	r.GET("/api/article/list/like", api.ArticleAPI.GetUserLikeCollectArticleList)
	r.GET("/api/article/list/publish", api.ArticleAPI.GetUsersArticleList)
	r.POST("/api/article/search", api.ArticleAPI.SearchArticle)
	r.GET("/api/article/:article", auth.Optional, api.ArticleAPI.GetArticleDetail)

	r.GET("/api/comment/admin/comments", auth.Required, api.CommentAPI.GetCommentAdminList)
	r.DELETE("/api/comment/admin/comments/:id", auth.Required, api.CommentAPI.DeleteComment)
	r.POST("/api/comment/article/collect", auth.Required, api.CommentAPI.CollectArticle)
	r.POST("/api/comment/article/like", auth.Required, api.CommentAPI.LikeArticle)
	r.POST("/api/comment/comment/comment", auth.Required, api.CommentAPI.CommentArticle)
	r.GET("/api/comment/article/:id/interaction", auth.Optional, api.CommentAPI.GetArticleInteraction)
	r.POST("/api/comment/articlelist/intercation", auth.Optional, api.CommentAPI.GetArticleListInteraction)
	r.POST("/api/comment/comment/top", api.CommentAPI.GetTopComment)
	r.POST("/api/comment/comment/tree", api.CommentAPI.GetTreeComment)
	r.POST("/api/comment/commet/top", api.CommentAPI.GetTopComment)

	r.POST("/api/site/dashboard/home", auth.Required, api.SiteAPI.AccessDashboard)
	r.PATCH("/api/site/friendlink/:id", auth.Required, api.SiteAPI.ApproveFriendLink)
	r.DELETE("/api/site/friendlink/:id", auth.Required, api.SiteAPI.DeleteFriendLink)
	r.GET("/api/site/friendlink/admin/list", auth.Required, api.SiteAPI.GetFriendLinkAdminList)
	r.POST("/api/site/friendlink/apply", auth.Required, api.SiteAPI.ApplyFriendLink)
	r.GET("/api/site/friendlink/pending", auth.Required, api.SiteAPI.GetPendingFriendLinks)
	r.POST("/api/site/subscribe", auth.Required, api.SiteAPI.SubscribeNoviterra)
	r.GET("/api/site/subscribe/status", auth.Required, api.SiteAPI.GetSubscriptionStatus)
	r.POST("/api/site/unsubscribe", auth.Required, api.SiteAPI.UnsubscribeNoviterra)
	r.GET("/api/site/friendlink/list", api.SiteAPI.GetFriendLinkList)
	r.POST("/api/site/about", api.SiteAPI.GetAboutData)

	r.GET("/api/agent/status", api.AgentAPI.AgentStatus)
	r.POST("/api/agent/chat", auth.Optional, api.AgentAPI.Chat)
	r.POST("/api/agent/chat/stream", auth.Optional, api.AgentAPI.ChatStream)
	r.GET("/api/agent/sessions", auth.Required, api.AgentAPI.ListAgentSessions)
	r.GET("/api/agent/session/:session_id", auth.Required, api.AgentAPI.GetAgentSessionDetail)
	r.POST("/api/agent/deploy", auth.Required, api.AgentAPI.DeployAgent)
	r.POST("/api/agent/enabled", auth.Required, api.AgentAPI.SetAgentEnabled)
	r.POST("/api/agent/knowledge/sync", auth.Required, api.AgentAPI.SyncKnowledge)
	r.POST("/api/agent/knowledge/blog", auth.Required, api.AgentAPI.InputBlogData)
	r.GET("/api/agent/knowledge/blog", auth.Required, api.AgentAPI.ListBlogData)
	r.DELETE("/api/agent/knowledge/blog/:blog_id", auth.Required, api.AgentAPI.DeleteBlogData)

	r.POST("/api/file/delete/image", auth.Required, api.FileAPI.DeleteImageFile)
	r.POST("/api/file/upload/image", auth.Required, api.FileAPI.UploadImage)
}
