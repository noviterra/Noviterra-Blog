package gateway

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Noviterra/server/api/response"
	"Noviterra/server/internal/settings"

	"github.com/gin-gonic/gin"
)

func Router(c settings.Endpoint) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	if err := r.SetTrustedProxies(nil); err != nil {
		panic(err)
	}

	if settings.Bool("HTTP_LOG_MIDDLEWARE", false) {
		r.Use(gin.Logger())
	}

	r.Use(gin.CustomRecovery(func(ctx *gin.Context, _ any) {
		response.Error(ctx, errors.New("internal error"))
	}))
	r.Use(requestLimits(c.Timeout))

	return r
}

func requestLimits(timeout time.Duration) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		maxBytes := int64(8 << 20)
		switch ctx.FullPath() {
		case "/api/file/upload/image":
			maxBytes = 20 << 20
		case "/api/user/updateinfo":
			maxBytes = 6 << 20
		}

		ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxBytes)

		if timeout > 0 {
			requestCtx, cancel := context.WithTimeout(ctx.Request.Context(), timeout)
			defer cancel()

			ctx.Request = ctx.Request.WithContext(requestCtx)
		}

		ctx.Next()
	}
}

func Serve(c settings.Endpoint, engine *gin.Engine) {
	s := http.Server{
		Addr:              c.Address,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	done := make(chan error, 1)
	log.Printf("%s listening on %s", c.Name, c.Address)
	go func() {
		done <- s.ListenAndServe()
	}()

	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			panic(err)
		}

	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := s.Shutdown(shutdown); err != nil {
			_ = s.Close()
		}
	}
}
