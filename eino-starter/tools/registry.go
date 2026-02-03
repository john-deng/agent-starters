package tools

import (
	"sync"

	"github.com/cloudwego/eino/components/tool"
)

// Registry holds all registered tools
type Registry struct {
	mu    sync.RWMutex
	tools map[string]tool.BaseTool
}

// NewRegistry creates a new tool registry
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]tool.BaseTool),
	}
}

// Register adds a tool to the registry
func (r *Registry) Register(t tool.BaseTool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	info, _ := t.Info(nil)
	r.tools[info.Name] = t
}

// Get retrieves a tool by name
func (r *Registry) Get(name string) tool.BaseTool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.tools[name]
}

// All returns all registered tools
func (r *Registry) All() []tool.BaseTool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]tool.BaseTool, 0, len(r.tools))
	for _, t := range r.tools {
		result = append(result, t)
	}
	return result
}

// GetByNames returns tools by their names
func (r *Registry) GetByNames(names ...string) []tool.BaseTool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]tool.BaseTool, 0, len(names))
	for _, name := range names {
		if t, ok := r.tools[name]; ok {
			result = append(result, t)
		}
	}
	return result
}

// Names returns all registered tool names
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}
	return names
}

// Has checks if a tool exists
func (r *Registry) Has(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.tools[name]
	return ok
}

// Remove removes a tool from the registry
func (r *Registry) Remove(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.tools, name)
}
