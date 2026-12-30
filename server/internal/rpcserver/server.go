package rpcserver

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Noviterra/server/internal/settings"
	"Noviterra/server/pkg/shared/logging"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

// 一元请求通过拦截器鉴权，助手的流式请求在业务入口单独鉴权。
func New(endpoint settings.Endpoint, auth grpc.UnaryServerInterceptor) *grpc.Server {
	server := grpc.NewServer(
		grpc.MaxRecvMsgSize(20<<20),
		grpc.ChainUnaryInterceptor(
			recoverUnary,
			deadline(endpoint.Timeout),
			auth,
		),
		grpc.StreamInterceptor(recoverStream),
	)

	grpc_health_v1.RegisterHealthServer(server, health.NewServer())

	return server
}

func deadline(timeout time.Duration) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		next grpc.UnaryHandler,
	) (any, error) {
		if timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}

		return next(ctx, req)
	}
}

func recoverUnary(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	next grpc.UnaryHandler,
) (resp any, err error) {
	defer catch(ctx, info.FullMethod, &err)
	return next(ctx, req)
}

func recoverStream(
	srv any,
	stream grpc.ServerStream,
	info *grpc.StreamServerInfo,
	next grpc.StreamHandler,
) (err error) {
	defer catch(stream.Context(), info.FullMethod, &err)
	return next(srv, stream)
}

func catch(ctx context.Context, method string, err *error) {
	if recover() != nil {
		logging.Logger(ctx, "grpc", method).Error("RPC 处理异常")
		*err = status.Error(codes.Internal, "服务暂不可用")
	}
}

func Serve(c settings.Endpoint, s *grpc.Server) {
	ln, err := net.Listen("tcp", c.Address)
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	done := make(chan error, 1)
	log.Printf("%s listening on %s", c.Name, ln.Addr())
	go func() {
		done <- s.Serve(ln)
	}()

	select {
	case err := <-done:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			panic(err)
		}

	case <-ctx.Done():
		timer := time.AfterFunc(10*time.Second, s.Stop)
		defer timer.Stop()

		s.GracefulStop()
	}
}
