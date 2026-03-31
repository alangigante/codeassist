package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/aland/codeassist/agent"
	"github.com/aland/codeassist/engine"
	"github.com/aland/codeassist/project"
	"github.com/aland/codeassist/tools"

	tea "github.com/charmbracelet/bubbletea"
)

type appState int

const (
	stateInput appState = iota
	stateGenerating
	stateApproval
)

// Messages for bubbletea
type tokenMsg string
type doneMsg struct{ err error }
type toolCallMsg struct {
	name string
	args map[string]interface{}
	resp chan agent.ApprovalDecision
}
type toolResultMsg struct {
	name   string
	result string
	err    error
}
type thinkingMsg string

type Model struct {
	state       appState
	ag          *agent.Agent
	modelName   string
	baseURL     string
	project     project.Info
	input       string
	output      strings.Builder
	messages    []displayMessage
	currentTool *toolCallMsg
	thinking    string
	width       int
	height      int
	err         error
	quitting    bool
}

type displayMessage struct {
	role    string
	content string
}

// Run creates and runs the full TUI application.
func Run(eng *engine.Engine, reg *tools.Registry, proj project.Info) error {
	systemPrompt := agent.BuildSystemPrompt(proj.Name, proj.Type, proj.Root, proj.GitBranch)

	m := Model{
		state:     stateInput,
		modelName: eng.Opts().Model,
		baseURL:   eng.Opts().BaseURL,
		project:   proj,
		width:     80,
		height:    24,
	}

	p := tea.NewProgram(m, tea.WithAltScreen())

	callbacks := agent.Callbacks{
		OnToken: func(token string) {
			p.Send(tokenMsg(token))
		},
		OnToolCall: func(name string, args map[string]interface{}) agent.ApprovalDecision {
			resp := make(chan agent.ApprovalDecision, 1)
			p.Send(toolCallMsg{name: name, args: args, resp: resp})
			return <-resp
		},
		OnToolResult: func(name string, result string, err error) {
			p.Send(toolResultMsg{name: name, result: result, err: err})
		},
		OnThinking: func(status string) {
			p.Send(thinkingMsg(status))
		},
	}

	m.ag = agent.New(eng, reg, systemPrompt, callbacks)

	// We need to update the model inside the program since bubbletea copies it
	// Use a goroutine-safe approach: store the agent reference
	agentRef := m.ag

	// Override the model in the program with one that has the agent
	p = tea.NewProgram(Model{
		state:     stateInput,
		ag:        agentRef,
		modelName: eng.Opts().Model,
		baseURL:   eng.Opts().BaseURL,
		project:   proj,
		width:     80,
		height:    24,
	}, tea.WithAltScreen())

	// Re-wire callbacks to the correct program instance
	agentRef.SetCallbacks(agent.Callbacks{
		OnToken: func(token string) {
			p.Send(tokenMsg(token))
		},
		OnToolCall: func(name string, args map[string]interface{}) agent.ApprovalDecision {
			resp := make(chan agent.ApprovalDecision, 1)
			p.Send(toolCallMsg{name: name, args: args, resp: resp})
			return <-resp
		},
		OnToolResult: func(name string, result string, err error) {
			p.Send(toolResultMsg{name: name, result: result, err: err})
		},
		OnThinking: func(status string) {
			p.Send(thinkingMsg(status))
		},
	})

	_, err := p.Run()
	return err
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tokenMsg:
		m.output.WriteString(string(msg))
		return m, nil

	case thinkingMsg:
		m.thinking = string(msg)
		return m, nil

	case toolCallMsg:
		m.state = stateApproval
		m.currentTool = &msg
		m.thinking = ""
		return m, nil

	case toolResultMsg:
		result := msg.result
		if msg.err != nil {
			result = fmt.Sprintf("Error: %s", msg.err.Error())
		}
		if len(result) > 500 {
			result = result[:500] + "..."
		}
		m.messages = append(m.messages, displayMessage{
			role:    "tool:" + msg.name,
			content: result,
		})
		m.state = stateGenerating
		return m, nil

	case doneMsg:
		content := m.output.String()
		if content != "" {
			m.messages = append(m.messages, displayMessage{
				role:    "assistant",
				content: content,
			})
		}
		m.output.Reset()
		m.thinking = ""
		m.state = stateInput
		if msg.err != nil {
			m.err = msg.err
		}
		return m, nil
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.state {
	case stateInput:
		switch msg.Type {
		case tea.KeyCtrlC:
			m.quitting = true
			return m, tea.Quit

		case tea.KeyEnter:
			input := strings.TrimSpace(m.input)
			if input == "" {
				return m, nil
			}

			if strings.HasPrefix(input, "/") {
				return m.handleCommand(input)
			}

			m.messages = append(m.messages, displayMessage{
				role:    "user",
				content: input,
			})
			userInput := input
			m.input = ""
			m.state = stateGenerating
			m.err = nil

			ag := m.ag
			return m, func() tea.Msg {
				err := ag.HandleUserInput(context.Background(), userInput)
				return doneMsg{err: err}
			}

		case tea.KeyBackspace:
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
			return m, nil

		default:
			if msg.Type == tea.KeyRunes {
				m.input += string(msg.Runes)
			} else if msg.Type == tea.KeySpace {
				m.input += " "
			}
			return m, nil
		}

	case stateGenerating:
		if msg.Type == tea.KeyCtrlC {
			m.state = stateInput
			content := m.output.String()
			if content != "" {
				m.messages = append(m.messages, displayMessage{
					role:    "assistant",
					content: content + "\n(interrupted)",
				})
			}
			m.output.Reset()
			m.thinking = ""
			return m, nil
		}

	case stateApproval:
		if m.currentTool != nil {
			switch msg.String() {
			case "y", "1":
				m.currentTool.resp <- agent.Approve
				m.currentTool = nil
				m.state = stateGenerating
			case "a", "2":
				m.currentTool.resp <- agent.ApproveSession
				m.currentTool = nil
				m.state = stateGenerating
			case "n", "3":
				m.currentTool.resp <- agent.Deny
				m.currentTool = nil
				m.state = stateGenerating
			}
		}
		return m, nil
	}

	return m, nil
}

func (m Model) handleCommand(input string) (tea.Model, tea.Cmd) {
	parts := strings.Fields(input)
	cmd := parts[0]

	switch cmd {
	case "/exit", "/quit", "/bye":
		m.quitting = true
		return m, tea.Quit

	case "/clear":
		m.messages = nil
		m.ag.ClearHistory()
		m.input = ""
		return m, nil

	case "/help":
		m.messages = append(m.messages, displayMessage{
			role: "system",
			content: `/help     - Show this help
/clear    - Clear conversation
/model    - Show current model
/project  - Show project info
/exit     - Quit CodeAssist

Tools: read_file, write_file, edit_file, list_files, search_code, run_command, tree`,
		})
		m.input = ""
		return m, nil

	case "/model":
		m.messages = append(m.messages, displayMessage{
			role:    "system",
			content: fmt.Sprintf("Model: %s\nEndpoint: %s", m.modelName, m.baseURL),
		})
		m.input = ""
		return m, nil

	case "/project":
		m.messages = append(m.messages, displayMessage{
			role: "system",
			content: fmt.Sprintf("Project: %s (%s)\nRoot: %s\nGit branch: %s",
				m.project.Name, m.project.Type, m.project.Root, m.project.GitBranch),
		})
		m.input = ""
		return m, nil

	default:
		m.messages = append(m.messages, displayMessage{
			role:    "system",
			content: fmt.Sprintf("Unknown command: %s (type /help)", cmd),
		})
		m.input = ""
		return m, nil
	}
}

func (m Model) View() string {
	if m.quitting {
		return dimStyle.Render("Bye!") + "\n"
	}

	var sb strings.Builder

	// Header
	header := titleStyle.Render("  CodeAssist") + dimStyle.Render(fmt.Sprintf(" — %s (%s)", m.project.Name, m.modelName))
	sb.WriteString(header + "\n")
	sb.WriteString(dimStyle.Render(strings.Repeat("─", min(m.width, 120))) + "\n\n")

	// Messages
	for _, msg := range m.messages {
		switch {
		case msg.role == "user":
			sb.WriteString(userStyle.Render("You: ") + msg.content + "\n\n")
		case msg.role == "assistant":
			sb.WriteString(assistantStyle.Render("Assistant: ") + msg.content + "\n\n")
		case strings.HasPrefix(msg.role, "tool:"):
			toolName := strings.TrimPrefix(msg.role, "tool:")
			sb.WriteString(toolStyle.Render(fmt.Sprintf("  [%s] ", toolName)))
			for _, line := range strings.Split(msg.content, "\n") {
				if strings.HasPrefix(line, "+") {
					sb.WriteString(diffAddStyle.Render(line) + "\n")
				} else if strings.HasPrefix(line, "-") {
					sb.WriteString(diffRemoveStyle.Render(line) + "\n")
				} else {
					sb.WriteString(dimStyle.Render(line) + "\n")
				}
			}
			sb.WriteString("\n")
		case msg.role == "system":
			sb.WriteString(dimStyle.Render(msg.content) + "\n\n")
		}
	}

	// Streaming output
	if m.state == stateGenerating {
		if current := m.output.String(); current != "" {
			sb.WriteString(assistantStyle.Render("Assistant: ") + current)
		}
		if m.thinking != "" {
			sb.WriteString(dimStyle.Render(fmt.Sprintf("\n⠋ %s", m.thinking)))
		}
		sb.WriteString("\n")
	}

	// Approval
	if m.state == stateApproval && m.currentTool != nil {
		sb.WriteString("\n")
		var argsStr string
		for k, v := range m.currentTool.args {
			argsStr += fmt.Sprintf("  %s: %v\n", k, v)
		}
		box := fmt.Sprintf("Tool: %s\n%s\n[y] Approve  [a] Allow for session  [n] Deny",
			m.currentTool.name, argsStr)
		sb.WriteString(approvalBoxStyle.Render(box) + "\n")
	}

	// Error
	if m.err != nil {
		sb.WriteString(errorStyle.Render(fmt.Sprintf("\nError: %s", m.err.Error())) + "\n")
	}

	// Input
	if m.state == stateInput {
		sb.WriteString(dimStyle.Render(strings.Repeat("─", min(m.width, 120))) + "\n")
		sb.WriteString(promptStyle.Render(">>> ") + m.input + dimStyle.Render("█"))
	}

	return sb.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
