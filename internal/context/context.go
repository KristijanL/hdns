package context

import (
	"fmt"
	"os"
	"path/filepath"

	"hdns/pkg/types"
	"github.com/pelletier/go-toml/v2"
)

const (
	ConfigDirName = "hdns"
	ConfigFile    = "cli.toml"
)

// Config matches hcloud's cli.toml structure
type Config struct {
	ActiveContext string              `toml:"active_context"`
	Contexts      []types.Context     `toml:"contexts"`
}

// Manager handles context operations
type Manager struct {
	configDir string
}

// NewManager creates a new context manager
func NewManager() (*Manager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".config", ConfigDirName)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	return &Manager{
		configDir: configDir,
	}, nil
}

// readConfig reads the configuration from cli.toml
func (m *Manager) readConfig() (*Config, error) {
	configFile := filepath.Join(m.configDir, ConfigFile)
	
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		return &Config{
			ActiveContext: "",
			Contexts:      []types.Context{},
		}, nil
	}

	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}

// writeConfig writes the configuration to cli.toml
func (m *Manager) writeConfig(config *Config) error {
	configFile := filepath.Join(m.configDir, ConfigFile)
	
	data, err := toml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	return os.WriteFile(configFile, data, 0644)
}

// List returns all available contexts
func (m *Manager) List() ([]types.Context, error) {
	config, err := m.readConfig()
	if err != nil {
		return nil, err
	}

	return config.Contexts, nil
}

// Create creates a new context
func (m *Manager) Create(name, token string) error {
	config, err := m.readConfig()
	if err != nil {
		return err
	}

	// Check if context already exists
	for _, ctx := range config.Contexts {
		if ctx.Name == name {
			return fmt.Errorf("context '%s' already exists", name)
		}
	}

	// Add new context
	newContext := types.Context{
		Name:  name,
		Token: token,
	}

	config.Contexts = append(config.Contexts, newContext)
	
	return m.writeConfig(config)
}

// Delete deletes a context
func (m *Manager) Delete(name string) error {
	config, err := m.readConfig()
	if err != nil {
		return err
	}

	var found bool
	var updatedContexts []types.Context
	
	for _, ctx := range config.Contexts {
		if ctx.Name != name {
			updatedContexts = append(updatedContexts, ctx)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("context '%s' not found", name)
	}

	// If we deleted the active context, unset it
	if config.ActiveContext == name {
		config.ActiveContext = ""
	}

	config.Contexts = updatedContexts
	return m.writeConfig(config)
}

// Use sets a context as active
func (m *Manager) Use(name string) error {
	config, err := m.readConfig()
	if err != nil {
		return err
	}

	// Check if context exists
	var found bool
	for _, ctx := range config.Contexts {
		if ctx.Name == name {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("context '%s' not found", name)
	}

	config.ActiveContext = name
	return m.writeConfig(config)
}

// GetActive returns the name of the active context
func (m *Manager) GetActive() (string, error) {
	config, err := m.readConfig()
	if err != nil {
		return "", err
	}

	if config.ActiveContext == "" {
		return "", fmt.Errorf("no active context set")
	}

	return config.ActiveContext, nil
}

// GetActiveContext returns the active context with its token
func (m *Manager) GetActiveContext() (*types.Context, error) {
	config, err := m.readConfig()
	if err != nil {
		return nil, err
	}

	if config.ActiveContext == "" {
		return nil, fmt.Errorf("no active context set")
	}

	for _, ctx := range config.Contexts {
		if ctx.Name == config.ActiveContext {
			return &ctx, nil
		}
	}

	return nil, fmt.Errorf("active context '%s' not found in contexts list", config.ActiveContext)
}

// Unset removes the active context setting
func (m *Manager) Unset() error {
	config, err := m.readConfig()
	if err != nil {
		return err
	}

	config.ActiveContext = ""
	return m.writeConfig(config)
}

// GetToken returns the token for a specific context or the active context
func (m *Manager) GetToken(contextName string) (string, error) {
	config, err := m.readConfig()
	if err != nil {
		return "", err
	}

	if contextName == "" {
		// Get active context token
		if config.ActiveContext == "" {
			return "", fmt.Errorf("no active context set")
		}
		contextName = config.ActiveContext
	}

	// Find the specific context
	for _, ctx := range config.Contexts {
		if ctx.Name == contextName {
			return ctx.Token, nil
		}
	}

	return "", fmt.Errorf("context '%s' not found", contextName)
}