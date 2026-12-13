package git

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	IgnoreScopeFile = "file"
	IgnoreScopeDir  = "dir"
	IgnoreScopeExt  = "ext"
)

func AddToGitignore(repoPath string, paths []string, scope string) error {
	if len(paths) == 0 {
		return nil
	}
	if scope == "" {
		scope = IgnoreScopeFile
	}

	ignorePath := filepath.Join(repoPath, ".gitignore")
	existing, err := readIgnorePatterns(ignorePath)
	if err != nil {
		return err
	}

	seen := patternSet(existing)
	newPatterns := make([]string, 0, len(paths))
	for _, path := range paths {
		pattern := buildIgnorePattern(path, scope)
		if pattern == "" {
			continue
		}
		key := normalizePattern(pattern)
		if seen[key] {
			continue
		}
		seen[key] = true
		newPatterns = append(newPatterns, pattern)
	}

	if len(newPatterns) == 0 {
		return nil
	}

	return appendToGitignore(ignorePath, newPatterns)
}

func buildIgnorePattern(path, scope string) string {
	normalized := filepath.ToSlash(strings.TrimSpace(path))
	if normalized == "" || normalized == "." {
		return ""
	}

	switch scope {
	case IgnoreScopeDir:
		dir := filepath.ToSlash(filepath.Dir(normalized))
		if dir == "." || dir == "" {
			name := filepath.Base(normalized)
			return name + "/"
		}
		return dir + "/"
	case IgnoreScopeExt:
		ext := filepath.Ext(normalized)
		if ext == "" {
			return filepath.Base(normalized)
		}
		return "*" + ext
	default:
		return normalized
	}
}

func readIgnorePatterns(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	defer file.Close()

	patterns := make([]string, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "!") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "!"))
		}
		if line != "" {
			patterns = append(patterns, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return patterns, nil
}

func patternSet(patterns []string) map[string]bool {
	set := make(map[string]bool, len(patterns))
	for _, pattern := range patterns {
		set[normalizePattern(pattern)] = true
	}
	return set
}

func normalizePattern(pattern string) string {
	return strings.ToLower(filepath.ToSlash(strings.TrimSpace(pattern)))
}

func appendToGitignore(path string, patterns []string) error {
	var builder strings.Builder
	needsLeadingNewline := false

	if data, err := os.ReadFile(path); err == nil {
		if len(data) > 0 {
			builder.Write(data)
			if data[len(data)-1] != '\n' {
				builder.WriteByte('\n')
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	} else {
		builder.WriteString("# Git ignore rules\n")
	}

	if builder.Len() > 0 && !strings.HasSuffix(builder.String(), "\n\n") {
		if !strings.HasSuffix(builder.String(), "\n") {
			needsLeadingNewline = true
		}
	}

	if needsLeadingNewline {
		builder.WriteByte('\n')
	}

	for i, pattern := range patterns {
		if i == 0 && !strings.HasSuffix(builder.String(), "\n") && builder.Len() > 0 {
			builder.WriteByte('\n')
		}
		builder.WriteString(pattern)
		builder.WriteByte('\n')
	}

	content := []byte(builder.String())
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return fmt.Errorf("写入 .gitignore 失败: %w", err)
	}
	return nil
}
