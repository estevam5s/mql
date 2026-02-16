package plugin

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"plugin"
	"sync"
)

var (
	ErrPluginNotFound   = fmt.Errorf("plugin não encontrado")
	ErrPluginAlreadyLoaded = fmt.Errorf("plugin já carregado")
	ErrPluginInvalid    = fmt.Errorf("plugin inválido")
)

type Plugin interface {
	Name() string
	Version() string
	Initialize() error
	Execute(ctx *Context) error
	Shutdown() error
}

type Context struct {
	Input  interface{}
	Output interface{}
	Params map[string]interface{}
}

type Manager struct {
	mu           sync.RWMutex
	plugins      map[string]Plugin
	pluginsDir   string
	enabled      map[string]bool
	loadOrder    []string
}

func NewManager(pluginsDir string) (*Manager, error) {
	if err := os.MkdirAll(pluginsDir, 0755); err != nil {
		return nil, err
	}

	return &Manager{
		plugins:    make(map[string]Plugin),
		pluginsDir: pluginsDir,
		enabled:    make(map[string]bool),
		loadOrder:  make([]string, 0),
	}, nil
}

func (m *Manager) LoadPlugin(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.plugins[name]; exists {
		return ErrPluginAlreadyLoaded
	}

	filepath := path.Join(m.pluginsDir, name+".so")
	pl, err := plugin.Open(filepath)
	if err != nil {
		return fmt.Errorf("falha ao abrir plugin: %w", err)
	}

	symPlugin, err := pl.Lookup("Plugin")
	if err != nil {
		return fmt.Errorf("símbolo Plugin não encontrado: %w", err)
	}

	plugin, ok := symPlugin.(Plugin)
	if !ok {
		return ErrPluginInvalid
	}

	if err := plugin.Initialize(); err != nil {
		return fmt.Errorf("falha ao inicializar plugin: %w", err)
	}

	m.plugins[name] = plugin
	m.loadOrder = append(m.loadOrder, name)
	m.enabled[name] = true

	return nil
}

func (m *Manager) UnloadPlugin(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	pl, exists := m.plugins[name]
	if !exists {
		return ErrPluginNotFound
	}

	if err := pl.Shutdown(); err != nil {
		return fmt.Errorf("falha ao encerrar plugin: %w", err)
	}

	delete(m.plugins, name)
	delete(m.enabled, name)

	for i, n := range m.loadOrder {
		if n == name {
			m.loadOrder = append(m.loadOrder[:i], m.loadOrder[i+1:]...)
			break
		}
	}

	return nil
}

func (m *Manager) EnablePlugin(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.plugins[name]; !exists {
		return ErrPluginNotFound
	}

	m.enabled[name] = true
	return nil
}

func (m *Manager) DisablePlugin(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.plugins[name]; !exists {
		return ErrPluginNotFound
	}

	m.enabled[name] = false
	return nil
}

func (m *Manager) ExecutePlugin(name string, ctx *Context) error {
	m.mu.RLock()
	pl, exists := m.plugins[name]
	enabled := m.enabled[name]
	m.mu.RUnlock()

	if !exists {
		return ErrPluginNotFound
	}

	if !enabled {
		return fmt.Errorf("plugin '%s' está desabilitado", name)
	}

	return pl.Execute(ctx)
}

func (m *Manager) ListPlugins() []PluginInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	infos := make([]PluginInfo, 0, len(m.plugins))
	for _, name := range m.loadOrder {
		pl := m.plugins[name]
		infos = append(infos, PluginInfo{
			Name:    pl.Name(),
			Version: pl.Version(),
			Enabled: m.enabled[name],
		})
	}

	return infos
}

type PluginInfo struct {
	Name    string
	Version string
	Enabled bool
}

type BuiltinPlugin struct {
	name    string
	version string
}

func (bp *BuiltinPlugin) Name() string    { return bp.name }
func (bp *BuiltinPlugin) Version() string { return bp.version }

type JSONPlugin struct {
	BuiltinPlugin
	config map[string]interface{}
}

func (jp *JSONPlugin) Initialize() error {
	return nil
}

func (jp *JSONPlugin) Execute(ctx *Context) error {
	data, err := json.Marshal(ctx.Input)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &ctx.Output)
}

func (jp *JSONPlugin) Shutdown() error {
	return nil
}

var _ = fmt.Sprintf

type PluginManifest struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	Author      string   `json:"author"`
	Depends     []string `json:"depends"`
}

func LoadManifest(filepath string) (*PluginManifest, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	var manifest PluginManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}

	return &manifest, nil
}
