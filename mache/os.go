package mache

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"gopkg.in/yaml.v3"
)

// GetConfigDir returns the configuration directory path for mache
func GetConfigDir() string {
	var dir string
	switch runtime.GOOS {
	case "windows":
		home := os.Getenv("USERPROFILE")
		if home == "" {
			log.Fatal("home directory not found")
		}
		dir = filepath.Join(home, "AppData", "Local", "mache")
		abs, e := filepath.Abs(dir)
		if e != nil {
			log.Fatal(e)
		}
		dir = abs
	case "linux":
		home := os.Getenv("HOME")
		if home == "" {
			log.Fatal("home directory not found")
		}
		dir = filepath.Join(home, ".config", "mache")
		abs, e := filepath.Abs(dir)
		if e != nil {
			log.Fatal(e)
		}
		dir = abs
	case "darwin":
		log.Fatal("support for darwin coming soon")
	default:
		log.Fatalf("OS %s is not supported", runtime.GOOS)
	}

	return dir
}

// InitConfigDir creates a configuration directory if one does not exist
func InitConfigDir(location string) error {
	_, e := os.Stat(location)
	if os.IsNotExist(e) {
		e = os.MkdirAll(location, os.ModePerm)
		if e != nil {
			return e
		}
		return nil
	}

	if e != nil {
		return e
	}

	return nil
}

var ErrConfigNotInitialized = errors.New("no configuration set")

func GetConfig() (*Config, error) {
	dir := GetConfigDir()
	configfile := filepath.Join(dir, "config.yaml")
	b, e := os.ReadFile(configfile)
	if os.IsNotExist(e) {
		if e := InitConfigDir(dir); e != nil {
			return nil, e
		}
		return nil, ErrConfigNotInitialized
	}

	var c Config
	e = yaml.Unmarshal(b, &c)
	if e != nil {
		return nil, e
	}

	cfg = &c

	return cfg, e
}
