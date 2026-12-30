package interceptor

import (
	"context"
	"errors"

	"Noviterra/server/pkg/shared/ctxdata"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type ServiceTokenConfig struct {
	SecretToken string
	SkipToken   string
}

type ServiceTokenInterceptor struct {
	ctxData *ctxdata.CtxData
	conf    ServiceTokenConfig
}

func NewServiceTokenInterceptor(
	ctxdata *ctxdata.CtxData,
	serviceTokenConfig ServiceTokenConfig,
) *ServiceTokenInterceptor {
	return &ServiceTokenInterceptor{
		ctxData: ctxdata,
		conf:    serviceTokenConfig,
	}
}

// 健康检查无需服务凭证。
var skipMethods = map[string]bool{
	"/grpc.health.v1.Health/Check": true,
	"/grpc.health.v1.Health/Watch": true,
}

func (si *ServiceTokenInterceptor) ServiceTokenInterceptor(secretToken, skipToken string) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		if skipMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, errors.New("metadata数据丢失！")
		}

		secretTokens := md.Get("service-token")
		if len(secretTokens) == 0 || secretTokens[0] != secretToken {
			return nil, errors.New("无效的service-token！")
		}

		// 通过服务鉴权的公开请求允许省略用户身份。
		skipTokens := md.Get("skip-token")
		if len(skipTokens) > 0 && skipTokens[0] == skipToken {
			return handler(ctx, req)
		}

		ids := md.Get("user-id")
		if len(ids) == 0 || ids[0] == "" {
			return nil, errors.New("user-id丢失！")
		}

		ctx = si.ctxData.StoreUserIDInContext(ctx, ids[0])
		return handler(ctx, req)
	}
}

func (si *ServiceTokenInterceptor) GetServiceTokenInConf() string {
	return si.conf.SecretToken
}

func (si *ServiceTokenInterceptor) GetSkipTokenInConf() string {
	return si.conf.SkipToken
}
