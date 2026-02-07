package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"leaner/pkg/logger"
)

// Trace 是一个中间件，用于生成traceID并注入带traceID的logger到上下文中
// accessLog: 专门用于访问日志记录的logger
// appLog: 应用运行日志的基础logger
func Trace(accessLog, appLog logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 生成traceID
		traceID := generateTraceID()

		// 创建带traceID的应用logger
		traceLogger := appLog.WithTraceID(traceID)

		// 创建新的上下文并注入logger
		ctx := context.Background()
		ctx = logger.ToContext(ctx, traceLogger)

		// 将上下文存入Gin的上下文中
		c.Set("traceID", traceID)
		c.Request = c.Request.WithContext(ctx)

		// 开始时间
		startTime := time.Now()

		// 处理请求
		c.Next()

		// 计算执行时间
		latency := time.Since(startTime)

		// 记录访问日志（使用访问日志logger），类似于Tomcat的访问日志风格
		accessLog.Info("Access log",
			"trace_id", traceID,
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"query", c.Request.URL.RawQuery,
			"ip", c.ClientIP(),
			"status", c.Writer.Status(),
			"start_time", startTime,
			"latency", latency,
		)
	}
}

// generateTraceID 生成一个唯一的traceID
func generateTraceID() string {
	return fmt.Sprintf("%s", uuid.New().String())
}

// GetLogger 从Gin上下文中获取带traceID的logger
func GetLogger(c *gin.Context) logger.Logger {
	ctx := c.Request.Context()
	return logger.FromContext(ctx)
}
