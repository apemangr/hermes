package config

import (
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/spf13/viper"
)

// Manager wraps viper with simple read/write helpers that mirror the legacy WritableOptions behaviour.
type Manager struct {
	v    *viper.Viper
	path string
	mu   sync.RWMutex
}

func Load(path string) (*Manager, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("json")

	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("config file not found at %s", path)
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	return &Manager{v: v, path: path}, nil
}

func (m *Manager) GetConfig() (Config, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var cfg Config
	if err := m.v.Unmarshal(&cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func (m *Manager) SaveConfig(cfg Config) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.v.Set("connectionStrings", cfg.ConnectionStrings)
	m.v.Set("Logging", cfg.Logging)
	m.v.Set("NLog", cfg.NLog)
	m.v.Set("CommChannels", cfg.CommChannels)
	m.v.Set("SmartMining", cfg.SmartMining)
	return m.v.WriteConfigAs(m.path)
}

func (m *Manager) GetCommChannels() (CommChannels, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var c CommChannels
	if err := m.v.UnmarshalKey("CommChannels", &c); err != nil {
		return c, err
	}
	return c, nil
}

func (m *Manager) UpdateCommChannels(fn func(*CommChannels)) (CommChannels, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var c CommChannels
	if err := m.v.UnmarshalKey("CommChannels", &c); err != nil {
		return c, err
	}
	fn(&c)
	m.v.Set("CommChannels", c)
	if err := m.v.WriteConfigAs(m.path); err != nil {
		return c, err
	}
	return c, nil
}

func (m *Manager) GetLogging() (Logging, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var l Logging
	if err := m.v.UnmarshalKey("Logging", &l); err != nil {
		return l, err
	}
	return l, nil
}

func (m *Manager) UpdateLogging(fn func(*Logging)) (Logging, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var l Logging
	if err := m.v.UnmarshalKey("Logging", &l); err != nil {
		return l, err
	}
	fn(&l)
	m.v.Set("Logging", l)
	if err := m.v.WriteConfigAs(m.path); err != nil {
		return l, err
	}
	return l, nil
}

func (m *Manager) GetSmartMining() (SmartMining, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var s SmartMining
	if err := m.v.UnmarshalKey("SmartMining", &s); err != nil {
		return s, err
	}
	return s, nil
}

func (m *Manager) UpdateSmartMining(fn func(*SmartMining)) (SmartMining, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var s SmartMining
	if err := m.v.UnmarshalKey("SmartMining", &s); err != nil {
		return s, err
	}
	fn(&s)
	m.v.Set("SmartMining", s)
	if err := m.v.WriteConfigAs(m.path); err != nil {
		return s, err
	}
	return s, nil
}
