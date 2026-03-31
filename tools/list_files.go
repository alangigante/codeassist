package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ListFilesTool struct{ WorkDir string }

func (t *ListFilesTool) Name() string        { return "list_files" }
func (t *ListFilesTool) Description() string  { return "List files in a directory, optionally filtered by glob pattern" }
func (t *ListFilesTool) RequiresApproval() bool { return false }

func (t *ListFilesTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Directory path (relative to project root, default: current directory)",
			},
			"pattern": map[string]interface{}{
				"type":        "string",
				"description": "Glob pattern to filter files (e.g. '*.go', '*.ts')",
			},
		},
	}
}

func (t *ListFilesTool) Execute(args map[string]interface{}) (string, error) {
	path, _ := args["path"].(string)
	pattern, _ := args["pattern"].(string)
	if path == "" {
		path = "."
	}

	fullPath := filepath.Join(t.WorkDir, path)

	var files []string
	maxFiles := 200

	err := filepath.WalkDir(fullPath, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if len(files) >= maxFiles {
			return filepath.SkipAll
		}

		name := d.Name()
		// Skip hidden and common non-essential directories
		if d.IsDir() && (name == ".git" || name == "node_modules" || name == ".next" || name == "__pycache__" || name == "vendor") {
			return filepath.SkipDir
		}

		if d.IsDir() {
			return nil
		}

		rel, _ := filepath.Rel(t.WorkDir, p)
		if pattern != "" {
			matched, _ := filepath.Match(pattern, name)
			if !matched {
				return nil
			}
		}

		files = append(files, rel)
		return nil
	})

	if err != nil {
		return "", fmt.Errorf("list files: %w", err)
	}

	if len(files) == 0 {
		return "No files found", nil
	}

	result := strings.Join(files, "\n")
	if len(files) >= maxFiles {
		result += fmt.Sprintf("\n... (showing first %d files, use a more specific path or pattern)", maxFiles)
	}
	return result, nil
}
