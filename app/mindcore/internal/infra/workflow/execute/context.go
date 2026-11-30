package execute

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var templateVarRe = regexp.MustCompile(`\{\{\.([a-zA-Z_][a-zA-Z0-9_]*)\}\}`)

// Context holds workflow variables during execution.
type Context struct {
	mu    sync.RWMutex
	vars  map[string]any
}

// NewContext creates an execution context, optionally seeded from input JSON.
func NewContext(inputJSON string) (*Context, error) {
	c := &Context{vars: make(map[string]any)}
	if inputJSON == "" {
		return c, nil
	}
	var input map[string]any
	if err := json.Unmarshal([]byte(inputJSON), &input); err != nil {
		return nil, fmt.Errorf("invalid input JSON: %w", err)
	}
	for k, v := range input {
		c.vars[k] = v
	}
	return c, nil
}

// Set stores a variable.
func (c *Context) Set(name string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.vars[name] = value
}

// Get returns a variable value.
func (c *Context) Get(name string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.vars[name]
	return v, ok
}

// GetString returns a variable as string.
func (c *Context) GetString(name string) string {
	v, ok := c.Get(name)
	if !ok || v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

// Snapshot returns a copy of all variables.
func (c *Context) Snapshot() map[string]any {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]any, len(c.vars))
	for k, v := range c.vars {
		out[k] = v
	}
	return out
}

// Substitute replaces {{.var}} placeholders in template with variable values.
func (c *Context) Substitute(template string) string {
	return templateVarRe.ReplaceAllStringFunc(template, func(match string) string {
		sub := templateVarRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		return c.GetString(sub[1])
	})
}

// MergeMemory loads string map into variables (does not overwrite existing keys).
func (c *Context) MergeMemory(mem map[string]string) {
	for k, v := range mem {
		if _, ok := c.Get(k); !ok {
			c.Set(k, v)
		}
	}
}

// DataInt64 reads int64 from node data map (JSON numbers are float64).
func DataInt64(data map[string]any, key string) (int64, bool) {
	if data == nil {
		return 0, false
	}
	v, ok := data[key]
	if !ok {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int:
		return int64(n), true
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	case string:
		i, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
		return i, err == nil
	default:
		return 0, false
	}
}

// DataString reads string from node data.
func DataString(data map[string]any, key string) string {
	if data == nil {
		return ""
	}
	v, ok := data[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}
