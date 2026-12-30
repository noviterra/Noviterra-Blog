package api

import (
	"context"
	"time"

	"Noviterra/server/internal/middleware"
	"Noviterra/server/internal/rpcclient"
	"Noviterra/server/internal/settings"
	"Noviterra/server/pkg/security/jwtauth"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/rpc/agent/types/agentrpc"
	"Noviterra/server/rpc/article/types/articlerpc"
	"Noviterra/server/rpc/comment/types/commentrpc"
	"Noviterra/server/rpc/file/types/filerpc"
	"Noviterra/server/rpc/identity/types/identityrpc"
	"Noviterra/server/rpc/notice/types/noticerpc"
	"Noviterra/server/rpc/site/types/siterpc"
	"Noviterra/server/rpc/user/types/userrpc"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
)

var check = validator.New()

type Base struct {
	*zap.Logger
	CtxData *ctxdata.CtxData
	Tokens  settings.Tokens
}

func (b Base) publicContext(c *gin.Context) context.Context {
	return metadata.AppendToOutgoingContext(c.Request.Context(),
		"service-token", b.Tokens.ServiceToken,
		"skip-token", b.Tokens.SkipToken,
	)
}

func (b Base) userContext(c *gin.Context, id string) context.Context {
	return metadata.AppendToOutgoingContext(c.Request.Context(),
		"service-token", b.Tokens.ServiceToken,
		"user-id", id,
	)
}

func (b Base) optionalContext(c *gin.Context) context.Context {
	if userID := b.CtxData.GetUserIDFromContext(c.Request.Context()); userID != "" {
		return b.userContext(c, userID)
	}

	return b.publicContext(c)
}

type Auth struct {
	Required gin.HandlerFunc
	Optional gin.HandlerFunc
}

type Handlers struct {
	IdentityAPI *IdentityAPI
	NoticeAPI   *NoticeAPI
	UserAPI     *UserAPI
	ArticleAPI  *ArticleAPI
	CommentAPI  *CommentAPI
	SiteAPI     *SiteAPI
	AgentAPI    *AgentAPI
	FileAPI     *FileAPI
}

func New(clients *rpcclient.Connections) (*Handlers, Auth) {
	base := Base{
		Logger:  zap.L(),
		CtxData: ctxdata.NewCtxData(),
		Tokens:  settings.ServiceTokens(),
	}

	const timeout = 15 * time.Second
	identity := identityrpc.NewIdentityServiceClient(clients.Dial(settings.Target("IDENTITY", 9001), timeout))

	auth := middleware.Auth{
		Parser: jwtauth.NewAuthentication(jwtauth.AuthenticationConfig{
			AccessSecret: settings.Required("JWT_ACCESS_SECRET"),
		}),
		Accounts:     identity,
		ServiceToken: base.Tokens.ServiceToken,
		Data:         base.CtxData,
	}

	handlers := &Handlers{
		IdentityAPI: &IdentityAPI{
			Base:   base,
			Client: identity,
		},
		NoticeAPI: &NoticeAPI{
			Base:   base,
			Client: noticerpc.NewNoticeServiceClient(clients.Dial(settings.Target("NOTICE", 9002), timeout)),
		},
		UserAPI: &UserAPI{
			Base:        base,
			Client:      userrpc.NewUserServiceClient(clients.Dial(settings.Target("USER", 9003), timeout)),
			ServerOwner: settings.String("SERVER_OWNER", "noviterra"),
		},
		ArticleAPI: &ArticleAPI{
			Base:   base,
			Client: articlerpc.NewArticleServiceClient(clients.Dial(settings.Target("ARTICLE", 9004), timeout)),
		},
		CommentAPI: &CommentAPI{
			Base:   base,
			Client: commentrpc.NewCommentServiceClient(clients.Dial(settings.Target("COMMENT", 9005), timeout)),
		},
		SiteAPI: &SiteAPI{
			Base:   base,
			Client: siterpc.NewSiteServiceClient(clients.Dial(settings.Target("SITE", 9006), timeout)),
		},
		AgentAPI: &AgentAPI{
			Base:          base,
			Client:        agentrpc.NewAgentServiceClient(clients.Dial(settings.Target("AGENT", 9007), 200*time.Second)),
			StreamTimeout: int64(settings.Int("AGENT_STREAM_TIMEOUT", 180)),
			Heartbeat:     int64(settings.Int("AGENT_HEARTBEAT", 15)),
		},
		FileAPI: &FileAPI{
			Base:   base,
			Client: filerpc.NewFileServiceClient(clients.Dial(settings.Target("FILE", 9008), timeout)),
		},
	}

	return handlers, Auth{
		Required: auth.Handler(false),
		Optional: auth.Handler(true),
	}
}
