package logging

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

	"go.uber.org/zap"
)

func Setup(service string) func() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}

	restore := zap.ReplaceGlobals(logger.Named(service))

	return func() {
		restore()
		_ = logger.Sync()
	}
}

func Logger(ctx context.Context, component, operation string, fields ...zap.Field) *zap.Logger {
	return zap.L().Named(component).With(zap.String("operation", operation)).With(fields...)
}

func Duration(start time.Time) zap.Field {
	return zap.Int64("duration-ms", time.Since(start).Milliseconds())
}

func Recover(ctx context.Context, component, operation string) {
	if v := recover(); v != nil {
		Logger(ctx, component, operation).Error("后台任务发生 panic",
			zap.String("panic", fmt.Sprint(v)),
			zap.ByteString("stack", debug.Stack()),
		)
	}
}
