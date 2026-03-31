package tools

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type SearchCodeTool struct{ WorkDir string }

func (t *SearchCodeTool) Name() string        { return "search_code" }
func (t *SearchCodeTool) Description() string  { return "Search for a pattern in code files using regex. Returns matching lines with file paths and line numbers." }
func (t *SearchCodeTool) RequiresApproval() bool { return false }

func (t *SearchCodeTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"required": []string{"pattern"},
		"properties": map[string]interface{}{
			"pattern": map[string]interface{}{
				"type":        "string",
				"description": "Regex pattern to search for",
			},
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Directory or file to search in (relative to project root, default: entire project)",
			},
			"glob": map[string]interface{}{
				"type":        "string",
				"description": "File glob filter (e.g. '*.go', '*.py')",
			},
		},
	}
}

func (t *SearchCodeTool) Execute(args map[string]interface{}) (string, error) {
	pattern, _ := args["pattern"].(string)
	path, _ := args["path"].(string)
	glob, _ := args["glob"].(string)

	if pattern == "" {
		return "", fmt.Errorf("pattern is required")
	}

	searchPath := t.WorkDir
	if path != "" {
		searchPath = filepath.Join(t.WorkDir, path)
	}

	// Try ripgrep first
	if rgPath, err := exec.LookPath("rg"); err == nil {
		return t.searchWithRg(rgPath, pattern, searchPath, glob)
	}

	// Fallback to pure Go search
	return t.searchPureGo(pattern, searchPath, glob)
}

func (t *SearchCodeTool) searchWithRg(rgPath, pattern, searchPath, glob string) (string, error) {
	args := []string{"-n", "--no-heading", "--max-count", "50", pattern, searchPath}
	if glob != "" {
		args = append([]string{"-g", glob}, args...)
	}

	cmd := exec.Command(rgPath, args...)
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "No matches found", nil
		}
		return "", fmt.Errorf("ripgrep: %w", err)
	}

	result := string(out)
	// Make paths relative to workdir
	result = strings.ReplaceAll(result, t.WorkDir+string(filepath.Separator), "")
	return result, nil
}

func (t *SearchCodeTool) searchPureGo(pattern, searchPath, glob string) (string, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return "", fmt.Errorf("invalid pattern: %w", err)
	}

	var results []string
	maxMatches := 50

	skipDirs := map[string]bool{
		".git": true, "node_modules": true, "vendor": true,
		"__pycache__": true, ".next": true, "build": true, "dist": true,
	}

	err = filepath.WalkDir(searchPath, func(p string, d os.DirEntry, err error) error {
		if err != nil || len(results) >= maxMatches {
			return nil
		}
		if d.IsDir() && skipDirs[d.Name()] {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}

		if glob != "" {
			matched, _ := filepath.Match(glob, d.Name())
			if !matched {
				return nil
			}
		}

		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		defer f.Close()

		rel, _ := filepath.Rel(t.WorkDir, p)
		scanner := bufio.NewScanner(f)
		lineNum := 0
		for scanner.Scan() && len(results) < maxMatches {
			lineNum++
			line := scanner.Text()
			if re.MatchString(line) {
				results = append(results, fmt.Sprintf("%s:%d:%s", rel, lineNum, line))
			}
		}
		return nil
	})

	if err != nil {
		return "", err
	}

	if len(results) == 0 {
		return "No matches found", nil
	}

	result := strings.Join(results, "\n")
	if len(results) >= maxMatches {
		result += "\n... (showing first 50 matches)"
	}
	return result, nil
}
