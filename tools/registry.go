package tools

import (
	"encoding/json"
	"fmt"

	"github.com/aland/codeassist/engine"
)

// Tool defines the interface that all tools must implement.
type Tool interface {
	Name() string
	Description() string
	Parameters() map[string]interface{}
	Execute(args map[string]interface{}) (string, error)
	RequiresApproval() bool
}

// Registry manages available tools.
type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Tool)}
}

func (r *Registry) Register(t Tool) {
	r.tools[t.Name()] = t
}

func (r *Registry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

func (r *Registry) Execute(name string, argsJSON json.RawMessage) (string, error) {
	t, ok := r.tools[name]
	if !ok {
		return "", fmt.Errorf("tool %q not found", name)
	}

	var args map[string]interface{}
	if err := json.Unmarshal(argsJSON, &args); err != nil {
		return "", fmt.Errorf("parse arguments for %q: %w", name, err)
	}

	return t.Execute(args)
}

// ToolDefs returns tool definitions in the format expected by Ollama API.
func (r *Registry) ToolDefs() []engine.ToolDef {
	var defs []engine.ToolDef
	for _, t := range r.tools {
		defs = append(defs, engine.ToolDef{
			Type: "function",
			Function: engine.ToolFunction{
				Name:        t.Name(),
				Description: t.Description(),
				Parameters:  t.Parameters(),
			},
		})
	}
	return defs
}

func (r *Registry) All() map[string]Tool {
	return r.tools
}

// RegisterAll registers the default set of code assistant tools.
func RegisterAll(r *Registry, workDir string) {
	r.Register(&ReadFileTool{WorkDir: workDir})
	r.Register(&WriteFileTool{WorkDir: workDir})
	r.Register(&EditFileTool{WorkDir: workDir})
	r.Register(&ListFilesTool{WorkDir: workDir})
	r.Register(&SearchCodeTool{WorkDir: workDir})
	r.Register(&RunCommandTool{WorkDir: workDir})
	r.Register(&TreeTool{WorkDir: workDir})
}
