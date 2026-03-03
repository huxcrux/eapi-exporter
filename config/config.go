package config

import (
	"fmt"
	"net"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Listen   string                  `yaml:"listen"`
	Defaults TargetConfig            `yaml:"defaults"`
	Targets  map[string]TargetConfig `yaml:"targets"`
}

type TargetConfig struct {
	Address   string `yaml:"address"`
	Username  string `yaml:"username"`
	Password  string `yaml:"password"`
	Transport string `yaml:"transport"`
	Port      int    `yaml:"port"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	cfg := &Config{
		Listen: ":9200",
		Defaults: TargetConfig{
			Transport: "https",
			Port:      443,
		},
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	return cfg, nil
}

// ForTarget returns the effective config for a target, merging with defaults.
// If no explicit address is configured, the target name is used as the address.
func (c *Config) ForTarget(target string) TargetConfig {
	tc, ok := c.Targets[target]
	if !ok {
		tc = TargetConfig{}
	}

	if tc.Address == "" {
		if c.Defaults.Address != "" {
			tc.Address = c.Defaults.Address
		} else {
			tc.Address = target
		}
	}
	if tc.Username == "" {
		tc.Username = c.Defaults.Username
	}
	if tc.Password == "" {
		tc.Password = c.Defaults.Password
	}
	if tc.Transport == "" {
		tc.Transport = c.Defaults.Transport
	}
	if tc.Port == 0 {
		tc.Port = c.Defaults.Port
	}

	return tc
}

// Host returns the address formatted for use in URLs.
// IPv6 addresses are wrapped in brackets as required by RFC 3986.
func (tc TargetConfig) Host() string {
	addr := tc.Address
	// If it contains a colon and is not already bracketed, it's IPv6
	if net.ParseIP(addr) != nil && addr[0] != '[' && isIPv6(addr) {
		return "[" + addr + "]"
	}
	return addr
}

func isIPv6(addr string) bool {
	for i := 0; i < len(addr); i++ {
		if addr[i] == ':' {
			return true
		}
	}
	return false
}
