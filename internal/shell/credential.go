package shell

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/z-git-tools/mygo/internal/subprocess"
)

func OpenCredentialManager() error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// Modern Credential Manager CPL; user must switch to “Windows 凭据”.
		cmd = subprocess.HiddenCommand("control", "/name", "Microsoft.CredentialManager")
	case "darwin":
		cmd = exec.Command("open", "-a", "Keychain Access")
	default:
		return fmt.Errorf("当前系统请手动打开凭据/密钥管理工具")
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("打开凭据管理器失败: %w", err)
	}
	return nil
}
