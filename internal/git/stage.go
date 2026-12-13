package git

import (
	"fmt"
	"strings"
)

func Stage(repoPath string, paths []string) error {
	args := append([]string{"add", "--"}, paths...)
	_, err := Run(repoPath, args...)
	return err
}

func StageAll(repoPath string) error {
	_, err := Run(repoPath, "add", "-A")
	return err
}

func Unstage(repoPath string, paths []string) error {
	if !HasCommits(repoPath) {
		args := append([]string{"rm", "--cached", "-f", "--"}, paths...)
		_, err := Run(repoPath, args...)
		return err
	}
	args := append([]string{"restore", "--staged", "--"}, paths...)
	_, err := Run(repoPath, args...)
	return err
}

func UnstageAll(repoPath string) error {
	if !HasCommits(repoPath) {
		_, err := Run(repoPath, "rm", "-r", "--cached", "-f", ".")
		return err
	}
	_, err := Run(repoPath, "restore", "--staged", ".")
	return err
}

func DiscardChanges(repoPath string, paths []string) error {
	if len(paths) == 0 {
		return nil
	}

	status, err := GetStatus(repoPath)
	if err != nil {
		return err
	}

	untracked := make(map[string]struct{}, len(status.Untracked))
	for _, file := range status.Untracked {
		untracked[file.Path] = struct{}{}
	}

	restorePaths := make([]string, 0, len(paths))
	cleanPaths := make([]string, 0)

	for _, path := range paths {
		if _, ok := untracked[path]; ok {
			cleanPaths = append(cleanPaths, path)
		} else {
			restorePaths = append(restorePaths, path)
		}
	}

	if len(restorePaths) > 0 {
		args := append([]string{"restore", "--"}, restorePaths...)
		if _, err := Run(repoPath, args...); err != nil {
			return err
		}
	}

	for _, path := range cleanPaths {
		if _, err := Run(repoPath, "clean", "-f", "--", path); err != nil {
			return err
		}
	}

	return nil
}

func Commit(repoPath, message string) error {
	unmerged, err := HasUnmergedFiles(repoPath)
	if err != nil {
		return err
	}
	if unmerged {
		return fmt.Errorf("仍有未解决的冲突文件，请先解决并暂存后再提交")
	}

	status, err := GetStatus(repoPath)
	if err != nil {
		return err
	}
	if !HasStagedChanges(status) {
		return fmt.Errorf("没有已暂存的更改，请先暂存文件后再提交")
	}

	message = strings.TrimSpace(message)
	if message == "" {
		if IsMergeInProgress(repoPath) {
			_, err = Run(repoPath, "commit", "--no-edit")
			return err
		}
		return fmt.Errorf("提交信息不能为空")
	}

	_, err = Run(repoPath, "commit", "-m", message)
	return err
}
