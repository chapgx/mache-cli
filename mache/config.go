// Package mache all logic core logic for interacting with
// the mache eco system
package mache

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const defaultServer = "mache.cgrichard.dev"

type CredentaiManager int

func (cm CredentaiManager) String() string {
	switch cm {
	case Cache:
		return "Cache"
	case Keyring:
		return "Keyring"
	default:
		return "Unknow"
	}
}

var cfg *Config

const (
	Cache CredentaiManager = iota + 1
	Keyring
)

type Config struct {
	Server     string `yaml:"server"` // server hosting mache resources
	Credential struct {
		Managed string `yaml:"managed"`
	} `yaml:"credential"` // how to manage your credentials
}

func (c Config) Write() error {
	b, e := yaml.Marshal(c)
	if e != nil {
		return e
	}
	dir := GetConfigDir()
	configfile := filepath.Join(dir, "config.yaml")
	e = os.WriteFile(configfile, b, os.ModePerm)
	return e
}

func ConfigSetServer(host string) error {
	c, e := GetConfig()
	if e != nil && e != ErrConfigNotInitialized {
		return e
	}

	if c == nil {
		c = &Config{}
	}

	c.Server = host
	return c.Write()
}
