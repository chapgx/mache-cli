// Package mache all logic core logic for interacting with
// the mache eco system
package mache

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/alecthomas/chroma/quick"
	"gopkg.in/yaml.v3"
)

const defaultServer = "mache.cgrichard.dev"

type CredentailManagerType int

func (cm CredentailManagerType) String() string {
	switch cm {
	case ManagerCache:
		return "Cache"
	case ManagerKeyring:
		return "Keyring"
	default:
		return "Unknow"
	}
}

// cfg is the configuration structure for the mache client hold in memory while porcess is executing
var cfg *Config

const (
	ManagerCache   CredentailManagerType = iota + 1 // Chache it temporary stores a token to interact with the server once expired you have to re-authencate
	ManagerKeyring                                  // Keyring stores the password in the system keyring. Uses to get new tokens automatically
)

// Config is the configuration structure for the mache client
type Config struct {
	Server     string      `yaml:"server"`     // server hosting mache resources
	Credential CredManager `yaml:"credential"` // how to manage your credentials (cache, keyring)
}

// Write writes the configuration to a file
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

// Print prints the configuration to stdout
func (c Config) Print() error {
	b, e := yaml.Marshal(c)
	if e != nil {
		return e
	}

	fmt.Println("")
	e = quick.Highlight(os.Stdout, string(b), "yaml", "terminal16m", "monokai")
	if e != nil {
		return e
	}
	fmt.Println("")

	return nil
}

func (c Config) PrintProp(name string) error {
	b, e := yaml.Marshal(c)
	if e != nil {
		return e
	}

	var placeholder map[string]any
	e = yaml.Unmarshal(b, &placeholder)
	if e != nil {
		return e
	}

	//TODO: drilling coinfiguration for lower multi level config
	val, ok := placeholder[name]
	if !ok {
		return fmt.Errorf("property %s not found", name)
	}

	b, e = yaml.Marshal(map[string]any{name: val})
	if e != nil {
		return e
	}

	fmt.Println("")
	e = quick.Highlight(os.Stdout, string(b), "yaml", "terminal16m", "monokai")
	if e != nil {
		return e
	}
	fmt.Println("")

	return nil
}

type CredManager struct {
	Managed     CredentailManagerType `yaml:"managed"`
	Initialized bool                  `yaml:"initialized"`
	Token       string                `yaml:"token"` // if possible it carries a token if not KeyRing config set
	Cookie      Cookie                `yaml:"cookie"`
}

// ConfigSetServer sets the server address for the mache client
func ConfigSetServer(host string) error {
	c, e := GetConfig()
	if e != nil {
		return e
	}

	//NOTE: not sure is needed
	if c == nil {
		c = &Config{}
	}

	c.Server = host
	return c.Write()
}

// new_default_config returns a default configuration
func new_default_config() *Config {
	return &Config{Server: defaultServer, Credential: CredManager{Managed: ManagerKeyring, Initialized: false}}
}

type Cookie struct {
	Name    string    `yaml:"name"`
	Path    string    `yaml:"path"`
	Domain  string    `yaml:"domain"`
	Expires time.Time `yaml:"expires"`
	Value   string    `yaml:"value"`
}

func (cookie Cookie) IsNil() bool {
	return cookie.Name == "" && cookie.Path == "" && cookie.Domain == "" && cookie.Expires.IsZero() && cookie.Value == ""
}
