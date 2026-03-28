package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// DefaultConfigFile is the config file path when CONFIG_FILE is unset.
const DefaultConfigFile = "config.json"

type Config struct {
	HTTPAddr string
	MongoURI string
	MongoDB  string
}

type fileConfig struct {
	HTTPAddr string `json:"http_addr"`
	MongoURI string `json:"mongo_uri"`
	MongoDB  string `json:"mongo_db"`
}

// Load reads defaults, then merges config.json (path from CONFIG_FILE or DefaultConfigFile),
// then applies environment variables — env always wins (Docker, CI, tests).
// The repository ships config.json with local-dev defaults so reviewers can run without extra setup.
//
// Listen address: HTTP_ADDR (e.g. :3000) takes precedence. If unset, HTTP_PORT is accepted
// for compatibility with tech-spec examples that use HTTP_PORT=3000 (mapped to :3000).
func Load() (Config, error) {
	c := Config{
		HTTPAddr: ":3000",
		MongoDB:  "inviter",
	}
	path := getenv("CONFIG_FILE", DefaultConfigFile)
	if err := mergeJSONFile(path, &c); err != nil {
		return Config{}, err
	}
	if v := strings.TrimSpace(os.Getenv("HTTP_ADDR")); v != "" {
		c.HTTPAddr = v
	} else if p := strings.TrimSpace(os.Getenv("HTTP_PORT")); p != "" {
		if strings.HasPrefix(p, ":") {
			c.HTTPAddr = p
		} else {
			c.HTTPAddr = ":" + p
		}
	}
	if v := os.Getenv("MONGO_URI"); v != "" {
		c.MongoURI = v
	}
	if v := os.Getenv("MONGO_DB"); v != "" {
		c.MongoDB = v
	}
	if c.MongoURI == "" {
		return Config{}, fmt.Errorf("MONGO_URI is required (config file %q or environment)", path)
	}
	return c, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func mergeJSONFile(path string, c *Config) error {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read config file: %w", err)
	}
	var f fileConfig
	if err := json.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("parse config file %s: %w", path, err)
	}
	if f.HTTPAddr != "" {
		c.HTTPAddr = f.HTTPAddr
	}
	if f.MongoURI != "" {
		c.MongoURI = f.MongoURI
	}
	if f.MongoDB != "" {
		c.MongoDB = f.MongoDB
	}
	return nil
}
