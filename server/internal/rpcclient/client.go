package rpcclient

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Connections belongs to one process. All clients are constructed during startup.
type Connections struct{ clients []*grpc.ClientConn }

func (c *Connections) Dial(target string, timeout time.Duration) *grpc.ClientConn {
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(20<<20)),
		grpc.WithUnaryInterceptor(func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
			if timeout > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, timeout)
				defer cancel()
			}
			return invoke(ctx, method, req, reply, cc, opts...)
		}))
	if err != nil {
		panic(err)
	}
	c.clients = append(c.clients, conn)
	return conn
}
func (c *Connections) Close() {
	for _, conn := range c.clients {
		_ = conn.Close()
	}
}
