package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type TreeTool struct{ WorkDir string }

func (t *TreeTool) Name() string        { return "tree" }
func (t *TreeTool) Description() string  { return "Show directory structure as a tree with files and folders" }
func (t *TreeTool) RequiresApproval() bool { return false }

func (t *TreeTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Root directory (relative to project root, default: current directory)",
			},
			"max_depth": map[string]interface{}{
				"type":        "integer",
				"description": "Maximum depth to display (default: 3)",
			},
		},
	}
}

func (t *TreeTool) Execute(args map[string]interface{}) (string, error) {
	path, _ := args["path"].(string)
	if path == "" {
		path = "."
	}

	maxDepth := 3
	if md, ok := args["max_depth"].(float64); ok {
		maxDepth = int(md)
	}

	fullPath := filepath.Join(t.WorkDir, path)

	skipDirs := map[string]bool{
		".git": true, "node_modules": true, "vendor": true,
		"__pycache__": true, ".next": true, "build": true,
		"dist": true, ".cache": true,
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%s/\n", path)

	totalFiles := 0
	totalDirs := 0

	err := filepath.WalkDir(fullPath, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		rel, _ := filepath.Rel(fullPath, p)
		if rel == "." {
			return nil
		}

		depth := strings.Count(rel, string(filepath.Separator)) + 1
		if depth > maxDepth {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() && skipDirs[d.Name()] {
			return filepath.SkipDir
		}

		indent := strings.Repeat("  ", depth)
		if d.IsDir() {
			fmt.Fprintf(&sb, "%s%s/\n", indent, d.Name())
			totalDirs++
		} else {
			fmt.Fprintf(&sb, "%s%s\n", indent, d.Name())
			totalFiles++
		}

		return nil
	})

	if err != nil {
		return "", fmt.Errorf("tree: %w", err)
	}

	fmt.Fprintf(&sb, "\n%d directories, %d files", totalDirs, totalFiles)
	return sb.String(), nil
}
