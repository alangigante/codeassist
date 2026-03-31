package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aland/codeassist/engine"
	"github.com/aland/codeassist/tools"
)

// ApprovalDecision represents the user's decision on a tool call.
type ApprovalDecision int

const (
	Approve ApprovalDecision = iota
	ApproveSession
	Deny
)

// Callbacks for TUI integration.
type Callbacks struct {
	OnToken      func(token string)
	OnToolCall   func(toolName string, args map[string]interface{}) ApprovalDecision
	OnToolResult func(toolName string, result string, err error)
	OnThinking   func(status string)
}

type Agent struct {
	engine      *engine.Engine
	registry    *tools.Registry
	history     []engine.Message
	systemPrompt string
	callbacks   Callbacks
	sessionAllow map[string]bool // tools allowed for the session
}

func New(eng *engine.Engine, reg *tools.Registry, systemPrompt string, cb Callbacks) *Agent {
	return &Agent{
		engine:       eng,
		registry:     reg,
		systemPrompt: systemPrompt,
		callbacks:    cb,
		sessionAllow: make(map[string]bool),
	}
}

func (a *Agent) SetCallbacks(cb Callbacks) {
	a.callbacks = cb
}

func (a *Agent) HandleUserInput(ctx context.Context, input string) error {
	a.history = append(a.history, engine.Message{
		Role:    "user",
		Content: input,
	})

	// Allow up to 10 tool-call rounds per user input
	for round := 0; round < 10; round++ {
		messages := a.buildMessages()
		toolDefs := a.registry.ToolDefs()

		if a.callbacks.OnThinking != nil {
			a.callbacks.OnThinking("Thinking...")
		}

		resp, err := a.engine.Chat(ctx, messages, toolDefs, a.callbacks.OnToken)
		if err != nil {
			return fmt.Errorf("engine chat: %w", err)
		}

		a.history = append(a.history, *resp)

		// No tool calls = final response
		if len(resp.ToolCalls) == 0 {
			return nil
		}

		// Process each tool call
		for _, tc := range resp.ToolCalls {
			var args map[string]interface{}
			if err := json.Unmarshal(tc.Function.Arguments, &args); err != nil {
				args = map[string]interface{}{"raw": string(tc.Function.Arguments)}
			}

			tool, ok := a.registry.Get(tc.Function.Name)
			if !ok {
				a.appendToolResult(tc, fmt.Sprintf("Error: tool %q not found", tc.Function.Name), nil)
				continue
			}

			// Check approval
			if tool.RequiresApproval() && !a.isAutoAllowed(tc.Function.Name, args) {
				if a.callbacks.OnToolCall != nil {
					decision := a.callbacks.OnToolCall(tc.Function.Name, args)
					switch decision {
					case Deny:
						a.appendToolResult(tc, "User denied this operation", nil)
						continue
					case ApproveSession:
						a.sessionAllow[tc.Function.Name] = true
					}
				}
			}

			if a.callbacks.OnThinking != nil {
				a.callbacks.OnThinking(fmt.Sprintf("Running %s...", tc.Function.Name))
			}

			result, err := a.registry.Execute(tc.Function.Name, tc.Function.Arguments)
			a.appendToolResult(tc, result, err)

			if a.callbacks.OnToolResult != nil {
				a.callbacks.OnToolResult(tc.Function.Name, result, err)
			}
		}
	}

	return nil
}

func (a *Agent) appendToolResult(tc engine.ToolCall, result string, err error) {
	content := result
	if err != nil {
		content = fmt.Sprintf("Error: %s", err.Error())
	}
	a.history = append(a.history, engine.Message{
		Role:       "tool",
		Content:    content,
		ToolCallID: tc.ID,
	})
}

func (a *Agent) isAutoAllowed(toolName string, args map[string]interface{}) bool {
	if a.sessionAllow[toolName] {
		return true
	}

	// Read-only tools are always auto-allowed
	switch toolName {
	case "read_file", "list_files", "search_code", "tree":
		return true
	}

	// For run_command, check against safe command list
	if toolName == "run_command" {
		if cmd, ok := args["command"].(string); ok {
			return tools.IsAutoAllowed(cmd)
		}
	}

	return false
}

func (a *Agent) buildMessages() []engine.Message {
	msgs := []engine.Message{
		{Role: "system", Content: a.systemPrompt},
	}
	msgs = append(msgs, a.history...)
	return msgs
}

func (a *Agent) ClearHistory() {
	a.history = nil
}

func (a *Agent) History() []engine.Message {
	return a.history
}

// BuildSystemPrompt creates the system prompt with project context.
func BuildSystemPrompt(projectName, projectType, workDir, gitBranch string) string {
	var sb strings.Builder
	sb.WriteString(`You are CodeAssist, an expert coding assistant running locally. You help users understand, navigate, modify, and debug code.

## Tools

You have tools available to interact with the codebase. When the model responds with tool_calls, the system will execute them and provide results.

## Guidelines
- Always read a file before modifying it
- Use search_code to find relevant code sections
- For edits, prefer edit_file (targeted replacement) over write_file (full overwrite)
- Explain your reasoning before making changes
- Break complex tasks into small steps
- When showing code changes, explain what changed and why

## Project Context
`)
	fmt.Fprintf(&sb, "Working directory: %s\n", workDir)
	if projectName != "" {
		fmt.Fprintf(&sb, "Project: %s (%s)\n", projectName, projectType)
	}
	if gitBranch != "" {
		fmt.Fprintf(&sb, "Git branch: %s\n", gitBranch)
	}

	return sb.String()
}
