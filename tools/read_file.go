package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ReadFileTool struct{ WorkDir string }

func (t *ReadFileTool) Name() string        { return "read_file" }
func (t *ReadFileTool) Description() string  { return "Read the contents of a file with line numbers" }
func (t *ReadFileTool) RequiresApproval() bool { return false }

func (t *ReadFileTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"required": []string{"path"},
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Path to the file to read (relative to project root)",
			},
		},
	}
}

func (t *ReadFileTool) Execute(args map[string]interface{}) (string, error) {
	path, _ := args["path"].(string)
	if path == "" {
		return "", fmt.Errorf("path is required")
	}

	fullPath := filepath.Join(t.WorkDir, path)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}

	lines := strings.Split(string(data), "\n")
	const maxLines = 2000
	truncated := false
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		truncated = true
	}

	var sb strings.Builder
	for i, line := range lines {
		fmt.Fprintf(&sb, "%4d\t%s\n", i+1, line)
	}

	if truncated {
		fmt.Fprintf(&sb, "\n... (truncated, showing first %d of %d lines)", maxLines, len(strings.Split(string(data), "\n")))
	}

	return sb.String(), nil
}
