package logging

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// Logger 创建带统一组件和操作标识的结构化日志器。
func Logger(
	ctx context.Context,
	component string,
	operation string,
	fields ...logx.LogField,
) logx.Logger {
	all := make([]logx.LogField, 0, len(fields)+2)
	all = append(all,
		logx.Field("component", component),
		logx.Field("operation", operation),
	)
	all = append(all, fields...)
	return logx.WithContext(logx.WithFields(ctx, all...))
}

// Duration 返回统一的毫秒耗时日志字段。
func Duration(start time.Time) logx.LogField {
	return logx.Field("duration-ms", time.Since(start).Milliseconds())
}

// Recover 记录后台 goroutine 中的 panic 并打印堆栈，避免进程无提示退出。
func Recover(
	ctx context.Context,
	component string,
	operation string,
) {
	if recovered := recover(); recovered != nil {
		Logger(ctx, component, operation).Error(
			"后台任务发生 panic",
			logx.Field("panic", fmt.Sprint(recovered)),
			logx.Field("stack", string(debug.Stack())),
		)
	}
}
