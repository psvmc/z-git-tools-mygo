package diag

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// 日志过大时轮转，只保留一份旧日志，避免长期运行无限增长。
const maxLogSize = 4 << 20

var (
	mu      sync.Mutex
	file    *os.File
	logPath string
)

// Init 打开用户配置目录下的诊断日志。
// 日志用于排查界面空白、前端报错、WebView2 卡死等问题，
// 因为发布版没有控制台，stderr 中的错误会直接丢失。
func Init() error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	logDir := filepath.Join(configDir, "z-git-tools", "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return err
	}

	path := filepath.Join(logDir, "app.log")
	if info, err := os.Stat(path); err == nil && info.Size() > maxLogSize {
		backup := path + ".1"
		_ = os.Remove(backup)
		_ = os.Rename(path, backup)
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}

	mu.Lock()
	file = f
	logPath = path
	mu.Unlock()

	return nil
}

// Path 返回诊断日志的绝对路径（未初始化时为空）。
func Path() string {
	mu.Lock()
	defer mu.Unlock()
	return logPath
}

// Logf 写入一行带时间戳的诊断日志，同时输出到标准 log（开发模式可见）。
func Logf(format string, args ...any) {
	line := fmt.Sprintf("%s %s",
		time.Now().Format("2006-01-02 15:04:05.000"),
		fmt.Sprintf(format, args...),
	)

	mu.Lock()
	if file != nil {
		_, _ = file.WriteString(line + "\n")
		_ = file.Sync()
	}
	mu.Unlock()

	log.Print(line)
}
