package logger

import (
	"context"
	"log/slog"
	"os"
)

// Logger 是日志接口
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	With(args ...any) Logger
	WithTraceID(traceID string) Logger
}

// logger 是Logger接口的实现
type logger struct {
	log *slog.Logger
}

// New 创建一个新的Logger实例
func New(config Config) Logger {
	var handler slog.Handler

	switch config.Output {
	case OutputConsole:
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: config.Level,
		})
	case OutputFile:
		handler = NewFileHandler(config.FileConfig)
	default:
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: config.Level,
		})
	}

	baseLogger := slog.New(handler)

	return &logger{
		log: baseLogger,
	}
}

// Debug 记录调试级别的日志
func (l *logger) Debug(msg string, args ...any) {
	l.log.Debug(msg, args...)
}

// Info 记录信息级别的日志
func (l *logger) Info(msg string, args ...any) {
	l.log.Info(msg, args...)
}

// Warn 记录警告级别的日志
func (l *logger) Warn(msg string, args ...any) {
	l.log.Warn(msg, args...)
}

// Error 记录错误级别的日志
func (l *logger) Error(msg string, args ...any) {
	l.log.Error(msg, args...)
}

// With 返回一个带有额外字段的新Logger
func (l *logger) With(args ...any) Logger {
	newLog := l.log.With(args...)
	return &logger{
		log: newLog,
	}
}

// WithTraceID 返回一个带有traceID的新Logger
func (l *logger) WithTraceID(traceID string) Logger {
	return l.With("trace_id", traceID)
}

// FromContext 从上下文中获取Logger
func FromContext(ctx context.Context) Logger {
	if log, ok := ctx.Value(loggerKey).(*logger); ok {
		return log
	}
	return New(DefaultConfig())
}

// ToContext 将Logger存入上下文
func ToContext(ctx context.Context, log Logger) context.Context {
	if l, ok := log.(*logger); ok {
		return context.WithValue(ctx, loggerKey, l)
	}
	return ctx
}

// loggerKey 是上下文中Logger的键
var loggerKey = &struct{}{}
