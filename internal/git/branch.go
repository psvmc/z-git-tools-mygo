package git

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/z-git-tools/mygo/internal/models"
)

func GetBranches(repoPath string) ([]models.BranchInfo, error) {
	output, err := Run(repoPath, "branch", "-a", "-vv", "--no-color")
	if err != nil {
		return nil, err
	}

	currentBranch := RunOptional(repoPath, "rev-parse", "--abbrev-ref", "HEAD")
	branches := make([]models.BranchInfo, 0)

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		isCurrent := strings.HasPrefix(line, "*")
		line = strings.TrimPrefix(line, "* ")
		line = strings.TrimPrefix(line, "  ")

		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		name := parts[0]
		isRemote := strings.HasPrefix(name, "remotes/")

		info := models.BranchInfo{
			Name:      name,
			IsCurrent: isCurrent,
			IsRemote:  isRemote,
		}

		if len(parts) >= 3 && strings.HasPrefix(parts[2], "[") {
			parseTrackingInfo(line, &info)
		}

		if !isRemote && name == currentBranch {
			info.IsCurrent = true
		}

		branches = append(branches, info)
	}

	return branches, nil
}

func parseTrackingInfo(line string, info *models.BranchInfo) {
	start := strings.Index(line, "[")
	end := strings.Index(line, "]")
	if start == -1 || end == -1 || end <= start {
		return
	}

	tracking := line[start+1 : end]
	colon := strings.Index(tracking, ":")
	if colon == -1 {
		info.Upstream = strings.TrimSpace(tracking)
		return
	}

	info.Upstream = strings.TrimSpace(tracking[:colon])
	aheadBehind := strings.TrimSpace(tracking[colon+1:])
	if aheadBehind == "" || aheadBehind == "gone" {
		return
	}
	parseAheadBehind(aheadBehind, info)
}

func parseAheadBehind(value string, info *models.BranchInfo) {
	parts := strings.Split(value, ", ")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "ahead ") {
			info.Ahead, _ = strconv.Atoi(strings.TrimPrefix(part, "ahead "))
		}
		if strings.HasPrefix(part, "behind ") {
			info.Behind, _ = strconv.Atoi(strings.TrimPrefix(part, "behind "))
		}
	}
}

func CheckoutBranch(repoPath, name string) error {
	_, err := Run(repoPath, "checkout", name)
	return err
}

func CreateBranch(repoPath, name string) error {
	_, err := Run(repoPath, "checkout", "-b", name)
	return err
}

func DeleteBranch(repoPath, name string) error {
	_, err := Run(repoPath, "branch", "-D", name)
	return err
}

func parseRemoteBranchName(fullName string) (remoteName, branchName string, err error) {
	fullName = strings.TrimSpace(fullName)
	if !strings.HasPrefix(fullName, "remotes/") {
		return "", "", fmt.Errorf("不是有效的远程分支名称")
	}

	rest := strings.TrimPrefix(fullName, "remotes/")
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("不是有效的远程分支名称")
	}
	if parts[1] == "HEAD" {
		return "", "", fmt.Errorf("无法删除远程 HEAD 引用")
	}

	return parts[0], parts[1], nil
}

func DeleteRemoteBranch(repoPath, fullName string) error {
	remoteName, branchName, err := parseRemoteBranchName(fullName)
	if err != nil {
		return err
	}

	_, err = RunWithTimeout(repoPath, remoteNetworkTimeout, "push", remoteName, "--delete", branchName)
	return err
}

func RenameBranch(repoPath, oldName, newName string) error {
	oldName = strings.TrimSpace(oldName)
	newName = strings.TrimSpace(newName)
	if oldName == "" || newName == "" {
		return fmt.Errorf("分支名称不能为空")
	}
	if oldName == newName {
		return nil
	}
	currentBranch := RunOptional(repoPath, "rev-parse", "--abbrev-ref", "HEAD")
	if currentBranch == oldName {
		_, err := Run(repoPath, "branch", "-m", newName)
		return err
	}
	_, err := Run(repoPath, "branch", "-m", oldName, newName)
	return err
}
