package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Info struct {
	Name      string
	Type      string
	Root      string
	GitBranch string
}

// Detect walks up from the given directory to find project markers.
func Detect(dir string) Info {
	info := Info{Root: dir}

	// Try to find project root by walking up
	current := dir
	for {
		if hasFile(current, ".git") {
			info.Root = current
			info.GitBranch = getGitBranch(current)
			break
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}

	// Detect project type
	if hasFile(info.Root, "go.mod") {
		info.Type = "go"
		info.Name = parseGoModule(filepath.Join(info.Root, "go.mod"))
	} else if hasFile(info.Root, "package.json") {
		info.Type = "node"
		info.Name = filepath.Base(info.Root)
	} else if hasFile(info.Root, "Cargo.toml") {
		info.Type = "rust"
		info.Name = filepath.Base(info.Root)
	} else if hasFile(info.Root, "pyproject.toml") || hasFile(info.Root, "setup.py") {
		info.Type = "python"
		info.Name = filepath.Base(info.Root)
	} else {
		info.Type = "unknown"
		info.Name = filepath.Base(info.Root)
	}

	return info
}

func hasFile(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func getGitBranch(dir string) string {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func parseGoModule(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return ""
}
