package tools

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type RunCommandTool struct{ WorkDir string }

func (t *RunCommandTool) Name() string        { return "run_command" }
func (t *RunCommandTool) Description() string  { return "Execute a shell command and return its output. Use for running tests, builds, git commands, etc." }
func (t *RunCommandTool) RequiresApproval() bool { return true }

func (t *RunCommandTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"required": []string{"command"},
		"properties": map[string]interface{}{
			"command": map[string]interface{}{
				"type":        "string",
				"description": "The shell command to execute",
			},
		},
	}
}

// Dangerous patterns that should always be denied
var denyPatterns = []string{
	"rm -rf /", "rm -rf ~", "rm -rf .",
	"sudo ", "chmod 777",
	"mkfs.", "dd if=",
	"> /dev/", "format c:",
	"del /f /s /q",
	"shutdown", "reboot",
}

// Commands that are safe and can be auto-approved
var autoAllowPrefixes = []string{
	"go test", "go build", "go run", "go vet", "go fmt",
	"npm test", "npm run", "npm install",
	"git status", "git log", "git diff", "git branch",
	"cat ", "head ", "tail ", "wc ",
	"ls", "dir", "pwd", "echo",
	"python -m pytest", "cargo test", "cargo build",
}

func IsDangerous(command string) bool {
	lower := strings.ToLower(command)
	for _, p := range denyPatterns {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

func IsAutoAllowed(command string) bool {
	lower := strings.ToLower(strings.TrimSpace(command))
	for _, prefix := range autoAllowPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func (t *RunCommandTool) Execute(args map[string]interface{}) (string, error) {
	command, _ := args["command"].(string)
	if command == "" {
		return "", fmt.Errorf("command is required")
	}

	if IsDangerous(command) {
		return "", fmt.Errorf("command denied: potentially dangerous operation")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/c", command)
	} else {
		cmd = exec.CommandContext(ctx, "bash", "-c", command)
	}
	cmd.Dir = t.WorkDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	var result strings.Builder
	if stdout.Len() > 0 {
		result.WriteString(stdout.String())
	}
	if stderr.Len() > 0 {
		if result.Len() > 0 {
			result.WriteString("\n")
		}
		result.WriteString("STDERR:\n")
		result.WriteString(stderr.String())
	}

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			result.WriteString("\n(command timed out after 60s)")
		} else {
			fmt.Fprintf(&result, "\nExit code: %s", err.Error())
		}
	}

	// Truncate very long output
	output := result.String()
	const maxLen = 50000
	if len(output) > maxLen {
		output = output[:maxLen] + "\n... (output truncated at 50KB)"
	}

	return output, nil
}
