package logger

import (
	"context"
	"log/slog"
	"testing"
)

// TestLogger 测试日志库的基本功能
func TestLogger(t *testing.T) {
	// 创建控制台日志
	consoleLogger := newLogger(Config{
		Output: OutputConsole,
		Level:  slog.LevelDebug,
	})

	// 记录基本日志
	consoleLogger.Debug("调试信息")
	consoleLogger.Info("信息")
	consoleLogger.Warn("警告")
	consoleLogger.Error("错误")

	// 创建带traceID的日志
	traceLogger := consoleLogger.WithTraceID("123456789")
	traceLogger.Info("带traceID的信息")

	// 创建文件日志
	fileLogger := newLogger(Config{
		Output: OutputFile,
		Level:  slog.LevelInfo,
		FileConfig: FileConfig{
			FilePath:   "logs/app.log",
			MaxSize:    100,
			MaxBackups: 10,
			MaxAge:     30,
			Compress:   true,
		},
	})

	// 记录文件日志
	fileLogger.Info("写入文件的信息")

	// 在上下文中传递日志
	ctx := context.Background()
	ctx = ToContext(ctx, traceLogger)

	// 从上下文中获取日志
	ctxLogger := FromContext(ctx)
	ctxLogger.Info("从上下文中获取的日志")
}

// TestLoggerWithContext 测试通过上下文传递日志
func TestLoggerWithContext(t *testing.T) {
	// 创建基础日志
	baseLogger := newLogger(Config{
		Output: OutputConsole,
		Level:  slog.LevelInfo,
	})

	// 创建带traceID的日志
	traceLogger := baseLogger.WithTraceID("test-trace-id")

	// 传递到上下文
	ctx := context.Background()
	ctx = ToContext(ctx, traceLogger)

	// 从上下文获取并使用
	ctxLogger := FromContext(ctx)
	ctxLogger.Info("从上下文中获取的日志，应该包含traceID")

	// 派生新的日志
	derivedLogger := ctxLogger.With("user_id", "123")
	derivedLogger.Info("派生的日志，包含user_id")
}
