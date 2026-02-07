package logger

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FileHandler 是支持日志轮转的文件处理器
type FileHandler struct {
	opts        slog.HandlerOptions
	file        *os.File
	mu          sync.Mutex
	fileConfig  FileConfig
	currentSize int64
}

// NewFileHandler 创建一个新的文件处理器
func NewFileHandler(config FileConfig) *FileHandler {
	// 确保日志目录存在
	if err := os.MkdirAll(filepath.Dir(config.FilePath), 0755); err != nil {
		panic("failed to create log directory: " + err.Error())
	}

	// 打开或创建日志文件
	file, err := os.OpenFile(config.FilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic("failed to open log file: " + err.Error())
	}

	// 获取文件当前大小
	fileInfo, err := file.Stat()
	if err != nil {
		panic("failed to get file info: " + err.Error())
	}

	return &FileHandler{
		opts: slog.HandlerOptions{
			Level: slog.LevelInfo,
		},
		file:        file,
		fileConfig:  config,
		currentSize: fileInfo.Size(),
	}
}

// Enabled 检查是否应该记录给定级别的日志
func (h *FileHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= h.opts.Level.Level()
}

// Handle 处理日志记录
func (h *FileHandler) Handle(ctx context.Context, record slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	// 检查是否需要轮转
	if h.needRotate() {
		if err := h.rotate(); err != nil {
			return err
		}
	}

	// 创建文本处理器来格式化日志
	handler := slog.NewTextHandler(h.file, &slog.HandlerOptions{
		Level: h.opts.Level,
	})

	// 处理日志记录
	err := handler.Handle(ctx, record)
	if err != nil {
		return err
	}

	// 更新当前文件大小
	fileInfo, err := h.file.Stat()
	if err != nil {
		return err
	}
	h.currentSize = fileInfo.Size()

	return nil
}

// WithAttrs 返回一个带有额外属性的新处理器
func (h *FileHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

// WithGroup 返回一个带有组名的新处理器
func (h *FileHandler) WithGroup(name string) slog.Handler {
	return h
}

// needRotate 检查是否需要轮转日志
func (h *FileHandler) needRotate() bool {
	return h.currentSize >= int64(h.fileConfig.MaxSize*1024*1024)
}

// rotate 执行日志轮转
func (h *FileHandler) rotate() error {
	// 关闭当前文件
	if err := h.file.Close(); err != nil {
		return err
	}

	// 创建备份文件
	backupPath := h.fileConfig.FilePath + "." + time.Now().Format("20060102150405")
	if err := os.Rename(h.fileConfig.FilePath, backupPath); err != nil {
		return err
	}

	// 打开新的日志文件
	file, err := os.OpenFile(h.fileConfig.FilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	// 更新文件和大小
	h.file = file
	h.currentSize = 0

	// 清理旧的备份文件
	h.cleanupBackups()

	return nil
}

// cleanupBackups 清理旧的备份文件
func (h *FileHandler) cleanupBackups() {
	files, err := filepath.Glob(h.fileConfig.FilePath + ".*")
	if err != nil {
		return
	}

	if len(files) <= h.fileConfig.MaxBackups {
		return
	}

	// 按时间排序并删除多余的文件
	// 这里简化实现，实际应该按文件修改时间排序
	for i := 0; i < len(files)-h.fileConfig.MaxBackups; i++ {
		os.Remove(files[i])
	}
}

// Close 关闭文件处理器
func (h *FileHandler) Close() error {
	return h.file.Close()
}
