package biz

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"
)

// SkillFile is a file stored alongside SKILL.md in a trpc-agent-go skill
// directory. Markdown and text files can be loaded as context; scripts and
// other files are staged into the skill workspace for execution.
type SkillFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func ParseSkillFilesJSON(raw string) ([]SkillFile, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	var files []SkillFile
	if err := json.Unmarshal([]byte(raw), &files); err != nil {
		return nil, fmt.Errorf("技能文件 JSON 无效")
	}

	seen := make(map[string]struct{}, len(files))
	for i := range files {
		clean, err := normalizeSkillFilePath(files[i].Path)
		if err != nil {
			return nil, fmt.Errorf("技能文件 %d：%w", i+1, err)
		}
		if _, ok := seen[clean]; ok {
			return nil, fmt.Errorf("技能文件路径 %q 重复", clean)
		}
		seen[clean] = struct{}{}
		files[i].Path = clean
	}
	return files, nil
}

func NormalizeSkillFilesJSON(raw string) (string, error) {
	files, err := ParseSkillFilesJSON(raw)
	if err != nil {
		return "", err
	}
	if files == nil {
		files = []SkillFile{}
	}
	data, err := json.Marshal(files)
	if err != nil {
		return "", fmt.Errorf("编码技能文件失败")
	}
	return string(data), nil
}

func normalizeSkillFilePath(value string) (string, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	clean := path.Clean(value)
	if value == "" || clean == "." {
		return "", fmt.Errorf("路径不能为空")
	}
	if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("路径 %q 必须位于技能目录内", value)
	}
	if strings.EqualFold(path.Base(clean), "SKILL.md") {
		return "", fmt.Errorf("SKILL.md 由技能正文管理")
	}
	return clean, nil
}
