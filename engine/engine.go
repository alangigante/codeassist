package engine

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type ToolCall struct {
	ID       string       `json:"id,omitempty"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

type FunctionCall struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type ToolDef struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

type Options struct {
	BaseURL     string
	Model       string
	Temperature float64
	TopP        float64
	TopK        int
	NumCtx      int
	NumPredict  int
}

func DefaultOptions() Options {
	return Options{
		BaseURL:     "http://localhost:11434",
		Model:       "qwen2.5-coder:7b",
		Temperature: 0.1,
		TopP:        0.9,
		TopK:        40,
		NumCtx:      8192,
		NumPredict:  4096,
	}
}

type Engine struct {
	opts   Options
	client *http.Client
}

func New(opts Options) *Engine {
	return &Engine{
		opts: opts,
		client: &http.Client{
			Timeout: 10 * time.Minute,
		},
	}
}

type chatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Tools    []ToolDef `json:"tools,omitempty"`
	Stream   bool      `json:"stream"`
	Options  struct {
		Temperature float64 `json:"temperature"`
		TopP        float64 `json:"top_p"`
		TopK        int     `json:"top_k"`
		NumCtx      int     `json:"num_ctx"`
		NumPredict  int     `json:"num_predict"`
	} `json:"options"`
}

type chatResponse struct {
	Model   string  `json:"model"`
	Message Message `json:"message"`
	Done    bool    `json:"done"`
}

type TokenCallback func(token string)

// Chat sends messages to the Ollama API and streams the response token by token.
func (e *Engine) Chat(ctx context.Context, messages []Message, tools []ToolDef, onToken TokenCallback) (*Message, error) {
	req := chatRequest{
		Model:    e.opts.Model,
		Messages: messages,
		Tools:    tools,
		Stream:   true,
	}
	req.Options.Temperature = e.opts.Temperature
	req.Options.TopP = e.opts.TopP
	req.Options.TopK = e.opts.TopK
	req.Options.NumCtx = e.opts.NumCtx
	req.Options.NumPredict = e.opts.NumPredict

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", e.opts.BaseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama API error (status %d): %s", resp.StatusCode, string(errBody))
	}

	var fullMessage Message
	fullMessage.Role = "assistant"

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var chunk chatResponse
		if err := json.Unmarshal(line, &chunk); err != nil {
			continue
		}

		if chunk.Message.Content != "" {
			fullMessage.Content += chunk.Message.Content
			if onToken != nil {
				onToken(chunk.Message.Content)
			}
		}

		if len(chunk.Message.ToolCalls) > 0 {
			fullMessage.ToolCalls = append(fullMessage.ToolCalls, chunk.Message.ToolCalls...)
		}

		if chunk.Done {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read response stream: %w", err)
	}

	return &fullMessage, nil
}

// Opts returns the engine options.
func (e *Engine) Opts() Options {
	return e.opts
}

// Ping checks if the Ollama server is reachable.
func (e *Engine) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", e.opts.BaseURL+"/", nil)
	if err != nil {
		return err
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("ollama não está rodando em %s — inicie com: ollama serve", e.opts.BaseURL)
	}
	defer resp.Body.Close()
	return nil
}

// ListModels returns available models from Ollama.
func (e *Engine) ListModels(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", e.opts.BaseURL+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	names := make([]string, len(result.Models))
	for i, m := range result.Models {
		names[i] = m.Name
	}
	return names, nil
}
