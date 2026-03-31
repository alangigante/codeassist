package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type EditFileTool struct{ WorkDir string }

func (t *EditFileTool) Name() string        { return "edit_file" }
func (t *EditFileTool) Description() string  { return "Replace a specific text section in a file. The old_text must match exactly." }
func (t *EditFileTool) RequiresApproval() bool { return true }

func (t *EditFileTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"required": []string{"path", "old_text", "new_text"},
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Path to the file to edit (relative to project root)",
			},
			"old_text": map[string]interface{}{
				"type":        "string",
				"description": "The exact text to find and replace",
			},
			"new_text": map[string]interface{}{
				"type":        "string",
				"description": "The replacement text",
			},
		},
	}
}

func (t *EditFileTool) Execute(args map[string]interface{}) (string, error) {
	path, _ := args["path"].(string)
	oldText, _ := args["old_text"].(string)
	newText, _ := args["new_text"].(string)
	if path == "" || oldText == "" {
		return "", fmt.Errorf("path and old_text are required")
	}

	fullPath := filepath.Join(t.WorkDir, path)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}

	content := string(data)
	count := strings.Count(content, oldText)
	if count == 0 {
		return "", fmt.Errorf("old_text not found in %s", path)
	}
	if count > 1 {
		return "", fmt.Errorf("old_text found %d times in %s — provide more context to make it unique", count, path)
	}

	newContent := strings.Replace(content, oldText, newText, 1)

	if err := os.WriteFile(fullPath, []byte(newContent), 0o644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}

	// Generate a simple diff summary
	oldLines := strings.Split(oldText, "\n")
	newLines := strings.Split(newText, "\n")

	var diff strings.Builder
	fmt.Fprintf(&diff, "--- %s\n+++ %s\n", path, path)
	for _, line := range oldLines {
		fmt.Fprintf(&diff, "- %s\n", line)
	}
	for _, line := range newLines {
		fmt.Fprintf(&diff, "+ %s\n", line)
	}

	return diff.String(), nil
}
