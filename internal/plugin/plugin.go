package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"plugin"
	"reflect"
	"sync"
	"time"
)

type PluginType string

const (
	PluginTypeFunction PluginType = "function"
	PluginTypeAggregation PluginType = "aggregation"
	PluginTypeTransform  PluginType = "transform"
	PluginTypeAuth      PluginType = "auth"
	PluginTypeStorage   PluginType = "storage"
)

type Plugin interface {
	Name() string
	Version() string
	Type() PluginType
	Execute(ctx *PluginContext) (*PluginResult, error)
}

type PluginContext struct {
	Input     interface{}
	Params    map[string]interface{}
	SessionID string
	UserID    string
	Database  string
	Collection string
}

type PluginResult struct {
	Output   interface{}
	Metadata map[string]interface{}
	Error    string
}

type PluginManager struct {
	mu          sync.RWMutex
	plugins     map[string]Plugin
	pluginPaths []string
	dataDir     string
}

type PluginMetadata struct {
	Name        string          `json:"name"`
	Version     string          `json:"version"`
	Type        PluginType      `json:"type"`
	Description string          `json:"description"`
	Author      string          `json:"author"`
	Params      []PluginParam   `json:"params"`
	Dependencies []string       `json:"dependencies"`
}

type PluginParam struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Default     string `json:"default"`
	Description string `json:"description"`
}

func NewPluginManager(dataDir string) *PluginManager {
	return &PluginManager{
		plugins:     make(map[string]Plugin),
		pluginPaths: []string{},
		dataDir:     dataDir,
	}
}

func (pm *PluginManager) LoadPlugin(pluginPath string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	plug, err := plugin.Open(pluginPath)
	if err != nil {
		return fmt.Errorf("falha ao carregar plugin: %v", err)
	}

	symPlugin, err := plug.Lookup("Plugin")
	if err != nil {
		return fmt.Errorf("símbolo Plugin não encontrado: %v", err)
	}

	var p Plugin
	var ok bool
	if p, ok = symPlugin.(Plugin); !ok {
		return fmt.Errorf("tipo Plugin inválido: %v", reflect.TypeOf(symPlugin))
	}

	pluginName := p.Name()
	if _, exists := pm.plugins[pluginName]; exists {
		return fmt.Errorf("plugin '%s' já carregado", pluginName)
	}

	pm.plugins[pluginName] = p
	pm.pluginPaths = append(pm.pluginPaths, pluginPath)

	return nil
}

func (pm *PluginManager) UnloadPlugin(name string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.plugins[name]; !exists {
		return fmt.Errorf("plugin '%s' não encontrado", name)
	}

	delete(pm.plugins, name)
	return nil
}

func (pm *PluginManager) GetPlugin(name string) (Plugin, bool) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	p, ok := pm.plugins[name]
	return p, ok
}

func (pm *PluginManager) ListPlugins() []PluginMetadata {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	metadata := make([]PluginMetadata, 0, len(pm.plugins))
	for _, p := range pm.plugins {
		metadata = append(metadata, PluginMetadata{
			Name:        p.Name(),
			Version:     p.Version(),
			Type:        p.Type(),
			Description: "Plugin carregado",
		})
	}

	return metadata
}

func (pm *PluginManager) ExecutePlugin(name string, ctx *PluginContext) (*PluginResult, error) {
	pm.mu.RLock()
	p, ok := pm.plugins[name]
	pm.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("plugin '%s' não encontrado", name)
	}

	return p.Execute(ctx)
}

type BuiltInFunctionPlugin struct {
	name        string
	version     string
	function    func(*PluginContext) (*PluginResult, error)
}

func NewBuiltInFunctionPlugin(name, version string, fn func(*PluginContext) (*PluginResult, error)) *BuiltInFunctionPlugin {
	return &BuiltInFunctionPlugin{
		name:     name,
		version:  version,
		function: fn,
	}
}

func (p *BuiltInFunctionPlugin) Name() string     { return p.name }
func (p *BuiltInFunctionPlugin) Version() string  { return p.version }
func (p *BuiltInFunctionPlugin) Type() PluginType { return PluginTypeFunction }
func (p *BuiltInFunctionPlugin) Execute(ctx *PluginContext) (*PluginResult, error) {
	return p.function(ctx)
}

func (pm *PluginManager) RegisterBuiltIn(name, version string, fn func(*PluginContext) (*PluginResult, error)) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.plugins[name] = NewBuiltInFunctionPlugin(name, version, fn)
}

type AggregationPlugin struct {
	name     string
	version  string
	aggs     map[string]func([]interface{}) (interface{}, error)
}

func (pm *PluginManager) RegisterAggregation(name, version string, aggFn func([]interface{}) (interface{}, error)) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if pm.plugins[name] == nil {
		pm.plugins[name] = &AggregationPlugin{
			name:    name,
			version: version,
			aggs:    make(map[string]func([]interface{}) (interface{}, error)),
		}
	}

	if agg, ok := pm.plugins[name].(*AggregationPlugin); ok {
		agg.aggs[name] = aggFn
	}
}

func (p *AggregationPlugin) Name() string     { return p.name }
func (p *AggregationPlugin) Version() string { return p.version }
func (p *AggregationPlugin) Type() PluginType { return PluginTypeAggregation }
func (p *AggregationPlugin) Execute(ctx *PluginContext) (*PluginResult, error) {
	aggName, ok := ctx.Params["aggregation"].(string)
	if !ok {
		return nil, errors.New("parâmetro 'aggregation' não encontrado")
	}

	values, ok := ctx.Input.([]interface{})
	if !ok {
		return nil, errors.New("input deve ser um array")
	}

	aggFn, ok := p.aggs[aggName]
	if !ok {
		return nil, fmt.Errorf("função de agregação '%s' não encontrada", aggName)
	}

	result, err := aggFn(values)
	if err != nil {
		return &PluginResult{Error: err.Error()}, nil
	}

	return &PluginResult{Output: result}, nil
}

func (pm *PluginManager) RegisterTransform(name, version string, transformFn func(interface{}) (interface{}, error)) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.plugins[name] = &TransformPlugin{
		name:    name,
		version: version,
		transform: transformFn,
	}
}

type TransformPlugin struct {
	name      string
	version   string
	transform func(interface{}) (interface{}, error)
}

func (p *TransformPlugin) Name() string     { return p.name }
func (p *TransformPlugin) Version() string { return p.version }
func (p *TransformPlugin) Type() PluginType { return PluginTypeTransform }
func (p *TransformPlugin) Execute(ctx *PluginContext) (*PluginResult, error) {
	result, err := p.transform(ctx.Input)
	if err != nil {
		return &PluginResult{Error: err.Error()}, nil
	}
	return &PluginResult{Output: result}, nil
}

func (pm *PluginManager) InitBuiltInPlugins() {
	pm.RegisterBuiltIn("upper", "1.0.0", func(ctx *PluginContext) (*PluginResult, error) {
		input, ok := ctx.Input.(string)
		if !ok {
			return &PluginResult{Error: "input deve ser string"}, nil
		}
		return &PluginResult{Output: toUpper(input)}, nil
	})

	pm.RegisterBuiltIn("lower", "1.0.0", func(ctx *PluginContext) (*PluginResult, error) {
		input, ok := ctx.Input.(string)
		if !ok {
			return &PluginResult{Error: "input deve ser string"}, nil
		}
		return &PluginResult{Output: toLower(input)}, nil
	})

	pm.RegisterBuiltIn("length", "1.0.0", func(ctx *PluginContext) (*PluginResult, error) {
		var length int
		switch v := ctx.Input.(type) {
		case string:
			length = len(v)
		case []interface{}:
			length = len(v)
		case map[string]interface{}:
			length = len(v)
		default:
			return &PluginResult{Error: "tipo não suportado"}, nil
		}
		return &PluginResult{Output: length}, nil
	})

	pm.RegisterBuiltIn("json_parse", "1.0.0", func(ctx *PluginContext) (*PluginResult, error) {
		input, ok := ctx.Input.(string)
		if !ok {
			return &PluginResult{Error: "input deve ser string JSON"}, nil
		}
		var result interface{}
		if err := json.Unmarshal([]byte(input), &result); err != nil {
			return &PluginResult{Error: err.Error()}, nil
		}
		return &PluginResult{Output: result}, nil
	})

	pm.RegisterBuiltIn("json_stringify", "1.0.0", func(ctx *PluginContext) (*PluginResult, error) {
		result, err := json.Marshal(ctx.Input)
		if err != nil {
			return &PluginResult{Error: err.Error()}, nil
		}
		return &PluginResult{Output: string(result)}, nil
	})

	pm.RegisterAggregation("sum", "1.0.0", func(values []interface{}) (interface{}, error) {
		var sum float64
		for _, v := range values {
			switch n := v.(type) {
			case int:
				sum += float64(n)
			case int64:
				sum += float64(n)
			case float64:
				sum += n
			}
		}
		return sum, nil
	})

	pm.RegisterAggregation("avg", "1.0.0", func(values []interface{}) (interface{}, error) {
		if len(values) == 0 {
			return float64(0), nil
		}
		var sum float64
		count := 0
		for _, v := range values {
			switch n := v.(type) {
			case int:
				sum += float64(n)
				count++
			case int64:
				sum += float64(n)
				count++
			case float64:
				sum += n
				count++
			}
		}
		if count == 0 {
			return float64(0), nil
		}
		return sum / float64(count), nil
	})

	pm.RegisterAggregation("min", "1.0.0", func(values []interface{}) (interface{}, error) {
		if len(values) == 0 {
			return nil, nil
		}
		min := values[0]
		for _, v := range values[1:] {
			if compareValues(v, min) < 0 {
				min = v
			}
		}
		return min, nil
	})

	pm.RegisterAggregation("max", "1.0.0", func(values []interface{}) (interface{}, error) {
		if len(values) == 0 {
			return nil, nil
		}
		max := values[0]
		for _, v := range values[1:] {
			if compareValues(v, max) > 0 {
				max = v
			}
		}
		return max, nil
	})

	pm.RegisterAggregation("count", "1.0.0", func(values []interface{}) (interface{}, error) {
		return len(values), nil
	})

	pm.RegisterTransform("base64_encode", "1.0.0", func(input interface{}) (interface{}, error) {
		str, ok := input.(string)
		if !ok {
			return nil, errors.New("input deve ser string")
		}
		return encodeBase64(str), nil
	})

	pm.RegisterTransform("base64_decode", "1.0.0", func(input interface{}) (interface{}, error) {
		str, ok := input.(string)
		if !ok {
			return nil, errors.New("input deve ser string")
		}
		return decodeBase64(str)
	})
}

func toUpper(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		result[i] = c
	}
	return string(result)
}

func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		result[i] = c
	}
	return string(result)
}

func compareValues(a, b interface{}) int {
	af := toFloat64(a)
	bf := toFloat64(b)
	if af < bf {
		return -1
	} else if af > bf {
		return 1
	}
	return 0
}

func toFloat64(v interface{}) float64 {
	switch n := v.(type) {
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case float64:
		return n
	default:
		return 0
	}
}

var base64Chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

func encodeBase64(input string) string {
	var result string
	var buf uint32
	var bits int

	for _, c := range []byte(input) {
		buf = (buf << 8) | uint32(c)
		bits += 8

		for bits >= 6 {
			bits -= 6
			idx := (buf >> bits) & 0x3F
			result += string(base64Chars[idx])
		}
	}

	if bits > 0 {
		buf <<= (6 - bits)
		idx := buf & 0x3F
		result += string(base64Chars[idx])
	}

	padding := (3 - len(input)%3) % 3
	for i := 0; i < padding; i++ {
		result += "="
	}

	return result
}

func decodeBase64(input string) (string, error) {
	var result string
	var buf uint32
	var bits int

	cleaned := input
	if len(cleaned) >= 4 && cleaned[len(cleaned)-2:] == "==" {
		cleaned = cleaned[:len(cleaned)-2]
	} else if len(cleaned) >= 1 && cleaned[len(cleaned)-1] == '=' {
		cleaned = cleaned[:len(cleaned)-1]
	}

	decodeMap := make(map[byte]int)
	for i, c := range base64Chars {
		decodeMap[byte(c)] = i
	}

	for _, c := range []byte(cleaned) {
		val, ok := decodeMap[c]
		if !ok {
			return "", fmt.Errorf("caractere base64 inválido: %c", c)
		}
		buf = (buf << 6) | uint32(val)
		bits += 6

		if bits >= 8 {
			bits -= 8
			result += string(byte((buf >> bits) & 0xFF))
		}
	}

	return result, nil
}

type PluginRegistry struct {
	mu          sync.RWMutex
	plugins     map[string]*PluginInfo
	pluginsDir  string
}

type PluginInfo struct {
	Name        string
	Version     string
	Type        PluginType
	Path        string
	Enabled     bool
	LoadedAt    time.Time
}

func NewPluginRegistry(pluginsDir string) *PluginRegistry {
	os.MkdirAll(pluginsDir, 0755)
	return &PluginRegistry{
		plugins:    make(map[string]*PluginInfo),
		pluginsDir: pluginsDir,
	}
}

func (pr *PluginRegistry) Discover() ([]*PluginInfo, error) {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	entries, err := os.ReadDir(pr.pluginsDir)
	if err != nil {
		return nil, err
	}

	discovered := make([]*PluginInfo, 0)
	for _, entry := range entries {
		if entry.IsDir() || path.Ext(entry.Name()) != ".so" {
			continue
		}

		pluginPath := path.Join(pr.pluginsDir, entry.Name())
		info := &PluginInfo{
			Name:     entry.Name(),
			Path:     pluginPath,
			Enabled:  false,
			LoadedAt: time.Now(),
		}
		pr.plugins[info.Name] = info
		discovered = append(discovered, info)
	}

	return discovered, nil
}

func (pr *PluginRegistry) GetPlugin(name string) (*PluginInfo, bool) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	info, ok := pr.plugins[name]
	return info, ok
}

func (pr *PluginRegistry) Enable(name string) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	info, ok := pr.plugins[name]
	if !ok {
		return fmt.Errorf("plugin '%s' não encontrado", name)
	}

	info.Enabled = true
	return nil
}

func (pr *PluginRegistry) Disable(name string) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	info, ok := pr.plugins[name]
	if !ok {
		return fmt.Errorf("plugin '%s' não encontrado", name)
	}

	info.Enabled = false
	return nil
}
