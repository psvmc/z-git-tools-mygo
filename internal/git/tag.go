package git

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/z-git-tools/mygo/internal/models"
)

func GetTags(repoPath string) ([]models.TagInfo, error) {
	if !HasCommits(repoPath) {
		return []models.TagInfo{}, nil
	}

	output, err := Run(
		repoPath,
		"for-each-ref",
		"--sort=-creatordate",
		"refs/tags",
		"--format=%(refname:short)|%(objectname:short)|%(*objectname:short)|%(subject)|%(creatordate:unix)",
	)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(output) == "" {
		return []models.TagInfo{}, nil
	}

	type tagged struct {
		info models.TagInfo
		date int64
	}
	entries := make([]tagged, 0)
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 5)
		if len(parts) < 2 {
			continue
		}
		tag := models.TagInfo{
			Name: parts[0],
			Hash: parts[1],
		}
		// 注解标签的 objectname 是 tag 对象，*objectname 才是它指向的提交。
		if len(parts) >= 3 && strings.TrimSpace(parts[2]) != "" {
			tag.Hash = strings.TrimSpace(parts[2])
		}
		if len(parts) >= 4 {
			tag.Message = parts[3]
		}
		var dateUnix int64
		if len(parts) == 5 {
			dateUnix, _ = strconv.ParseInt(strings.TrimSpace(parts[4]), 10, 64)
		}
		entries = append(entries, tagged{info: tag, date: dateUnix})
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].date != entries[j].date {
			return entries[i].date > entries[j].date
		}
		return entries[i].info.Name > entries[j].info.Name
	})

	tags := make([]models.TagInfo, 0, len(entries))
	for _, entry := range entries {
		tags = append(tags, entry.info)
	}
	return tags, nil
}

func GetRemoteTagIndex(repoPath string) (map[string][]string, error) {
	return loadRemoteTagIndex(repoPath)
}

func CreateTag(repoPath, name, message string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("标签名称不能为空")
	}
	if strings.TrimSpace(message) != "" {
		_, err := Run(repoPath, "tag", "-a", name, "-m", strings.TrimSpace(message))
		return err
	}
	_, err := Run(repoPath, "tag", name)
	return err
}

func DeleteTag(repoPath, name string, deleteRemote bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("标签名称不能为空")
	}

	var remoteNames []string
	if deleteRemote {
		var err error
		remoteNames, err = ListRemotesWithTag(repoPath, name)
		if err != nil {
			return err
		}
	}

	if _, err := Run(repoPath, "tag", "-d", name); err != nil {
		return err
	}

	for _, remote := range remoteNames {
		if _, err := Run(repoPath, "push", remote, ":refs/tags/"+name); err != nil {
			return fmt.Errorf("本地标签已删除，但远程 %s 删除失败: %w", remote, err)
		}
	}
	return nil
}

func ListRemotesWithTag(repoPath, name string) ([]string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("标签名称不能为空")
	}

	index, err := loadRemoteTagIndex(repoPath)
	if err != nil {
		return nil, err
	}
	return index[name], nil
}

func loadRemoteTagIndex(repoPath string) (map[string][]string, error) {
	remotes, err := GetRemotes(repoPath)
	if err != nil {
		return nil, err
	}

	index := make(map[string][]string)
	for _, remote := range remotes {
		output := RunOptional(repoPath, "ls-remote", "--tags", remote.Name)
		for _, line := range strings.Split(output, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.Fields(line)
			if len(parts) < 2 {
				continue
			}
			ref := parts[1]
			if !strings.HasPrefix(ref, "refs/tags/") {
				continue
			}
			tagName := strings.TrimPrefix(ref, "refs/tags/")
			tagName = strings.TrimSuffix(tagName, "^{}")
			index[tagName] = appendUnique(index[tagName], remote.Name)
		}
	}
	return index, nil
}

func appendUnique(items []string, value string) []string {
	for _, item := range items {
		if item == value {
			return items
		}
	}
	return append(items, value)
}

func PushTag(repoPath, remote, name string) error {
	remote = strings.TrimSpace(remote)
	name = strings.TrimSpace(name)
	if remote == "" {
		return fmt.Errorf("请选择远程仓库")
	}
	if name == "" {
		return fmt.Errorf("标签名称不能为空")
	}
	if err := ensureRemotePushURL(repoPath, remote); err != nil {
		return err
	}
	_, err := Run(repoPath, "push", remote, name)
	return err
}
