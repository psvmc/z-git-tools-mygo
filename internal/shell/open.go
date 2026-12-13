package shell

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func OpenFileInEditor(editorPath, filePath string) error {
	editorPath = strings.TrimSpace(editorPath)
	if editorPath == "" {
		return fmt.Errorf("请先在系统设置中配置默认文件编辑器")
	}

	absFile, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}

	cmd := exec.Command(editorPath, absFile)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	return nil
}

func OpenDirectory(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// explorer 是 GUI 程序，不能用 HiddenCommand（会隐藏窗口导致“没反应”）
		cmd = exec.Command("explorer", absPath)
	case "darwin":
		cmd = exec.Command("open", absPath)
	default:
		cmd = exec.Command("xdg-open", absPath)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("打开文件夹失败: %w", err)
	}
	return nil
}
