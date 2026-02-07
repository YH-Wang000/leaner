package logger

import (
	"log/slog"
)

// OutputType 定义日志输出类型
type OutputType string

const (
	// OutputConsole 输出到控制台
	OutputConsole OutputType = "console"
	// OutputFile 输出到文件
	OutputFile OutputType = "file"
)

// FileConfig 定义文件输出配置
type FileConfig struct {
	// FilePath 日志文件路径
	FilePath string
	// MaxSize 单个日志文件最大大小（MB）
	MaxSize int
	// MaxBackups 最大备份文件数
	MaxBackups int
	// MaxAge 最大日志文件保留天数
	MaxAge int
	// Compress 是否压缩备份文件
	Compress bool
}

// Config 定义日志配置
type Config struct {
	// Output 输出类型
	Output OutputType
	// Level 日志级别
	Level slog.Level
	// FileConfig 文件输出配置
	FileConfig FileConfig
}

// DefaultConfig 返回默认的日志配置
func DefaultConfig() Config {
	return Config{
		Output: OutputConsole,
		Level:  slog.LevelInfo,
		FileConfig: FileConfig{
			FilePath:   "logs/app.log",
			MaxSize:    100,
			MaxBackups: 10,
			MaxAge:     30,
			Compress:   true,
		},
	}
}
