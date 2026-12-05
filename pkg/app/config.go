package app

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// Config settings for main App.
type Config struct {
	Library []*PathConfig `json:"library"`
	Server  *ServerConfig `json:"server"`
	Feed    *FeedConfig   `json:"feed"`
	Tor     *TorConfig    `json:"tor,omitempty"`
}

// PathConfig settings for media library path.
type PathConfig struct {
	Path   string `json:"path"`
	Prefix string `json:"prefix"`
}

// ServerConfig settings for App Server.
type ServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// FeedConfig settings for App Feed.
type FeedConfig struct {
	ExternalURL string            `json:"external_url"`
	Title       string            `json:"title"`
	Link        string            `json:"link"`
	Description string            `json:"description"`
	Author      *FeedAuthorConfig `json:"author"`
	Copyright   string            `json:"copyright"`
}

// FeedAuthorConfig stores author configuration for FeedConfig.
type FeedAuthorConfig struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// TorConfig stores tor configuration.
type TorConfig struct {
	Enable     bool                 `json:"enable"`
	Controller *TorControllerConfig `json:"controller"`
}

// TorControllerConfig stores tor controller configuration.
type TorControllerConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password,omitempty"`
}

// DefaultConfig returns Config initialized with default values.
func DefaultConfig() *Config {
	return &Config{
		Library: []*PathConfig{
			{
				Path:   "videos",
				Prefix: "",
			},
		},
		Server: &ServerConfig{
			Host: "127.0.0.1",
			Port: 0,
		},
		Feed: &FeedConfig{
			ExternalURL: "",
			Title:       "Feed Title",
			Link:        "http://your-url.example/about",
			Description: "Feed Description",
			Author: &FeedAuthorConfig{
				Name:  "Author Name",
				Email: "author@somewhere.example",
			},
			Copyright: "Copyright Text",
		},
		Tor: &TorConfig{
			Enable: false,
			Controller: &TorControllerConfig{
				Host: "127.0.0.1",
				Port: 9051,
			},
		},
	}
}

// WriteFile writes a config into a JSON file.
func (c *Config) WriteFile(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	e := json.NewEncoder(f)
	e.SetIndent("", "    ")
	return e.Encode(c)
}

// ReadFile reads a JSON file into a config.
func (c *Config) ReadFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	d := json.NewDecoder(f)
	return d.Decode(c)
}

// Validate validates a config.
func (c *Config) Validate() error {
	for _, p := range c.Library {
		fp := path.Clean(filepath.ToSlash(p.Path))
		info, err := os.Stat(fp)
		if err != nil {
			return fmt.Errorf("config: %s: %w", fp, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("config: %s is not a directory", fp)
		}
		for _, p2 := range c.Library {
			if p == p2 {
				continue
			}
			fp2 := path.Clean(filepath.ToSlash(p2.Path))
			if fp == fp2 || strings.HasPrefix(fp, fp2+"/") {
				return fmt.Errorf("config: overlapping library path: %s, %s", p.Path, p2.Path)
			}
		}
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(c.Server.Host, strconv.Itoa(c.Server.Port)))
	if err != nil {
		return err
	}
	listener.Close()
	return nil
}
