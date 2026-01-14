// Package mache all logic core logic for interacting with
// the mache eco system
package mache

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alecthomas/chroma/quick"
	"gopkg.in/yaml.v3"
)

const defaultServer = "https://mache.cgrichard.dev"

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
	Server     Server      `yaml:"server"`     // server hosting mache resources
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

type Server struct {
	Host   string `yaml:"host"`
	Port   string `yaml:"port"`
	Schema string `yaml:"schema"`
}

func (s Server) String() string {
	str := fmt.Sprintf("%s://%s", s.Schema, s.Host)
	if s.Port != "" {
		str += ":" + s.Port
	}
	return str
}

func ParseServer(server string) (Server, error) {
	if server == "" {
		return Server{}, fmt.Errorf("server is nil")
	}
	parts := strings.Split(server, ":")
	schema := parts[0]

	if schema != "http" && schema != "https" {
		return Server{}, fmt.Errorf("invalid schema provided %s", schema)
	}

	if strings.Index(parts[1][:2], "//") != 0 {
		return Server{}, fmt.Errorf("expected to find // found %s", parts[1][:2])
	}

	parts[1] = parts[1][2:]
	host := strings.Split(parts[1], "/")[0]
	s := Server{Host: host, Schema: schema}
	if len(parts) == 3 {
		port := strings.Split(parts[2], "/")[0]
		s.Port = port
	}

	return s, nil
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

	server, e := ParseServer(host)
	if e != nil {
		return e
	}

	c.Server = server
	return c.Write()
}

// new_default_config returns a default configuration
func new_default_config() *Config {
	server, e := ParseServer(defaultServer)
	if e != nil {
		panic(e)
	}
	return &Config{Server: server, Credential: CredManager{Managed: ManagerKeyring, Initialized: false}}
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
