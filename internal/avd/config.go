// Package avd reads and rewrites Android Virtual Device configuration.
package avd

import (
	"os"
	"strings"
)

// Config is an AVD config.ini kept line by line, so rewriting it preserves
// comments, ordering, and keys avd-slim does not manage.
type Config struct {
	lines []string
}

// ParseConfig parses the contents of a config.ini file.
func ParseConfig(data string) *Config {
	data = strings.ReplaceAll(data, "\r\n", "\n")
	data = strings.TrimSuffix(data, "\n")
	if data == "" {
		return &Config{}
	}
	return &Config{lines: strings.Split(data, "\n")}
}

// LoadConfig reads a config.ini from disk.
func LoadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseConfig(string(b)), nil
}

func splitLine(line string) (key, value string, ok bool) {
	i := strings.IndexByte(line, '=')
	if i < 0 || strings.HasPrefix(strings.TrimSpace(line), "#") {
		return "", "", false
	}
	return strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:]), true
}

// Get returns the value of key, or "" when it is absent.
func (c *Config) Get(key string) string {
	for _, l := range c.lines {
		if k, v, ok := splitLine(l); ok && k == key {
			return v
		}
	}
	return ""
}

// Set replaces the value of key in place, or appends it when it is absent.
func (c *Config) Set(key, value string) {
	for i, l := range c.lines {
		if k, _, ok := splitLine(l); ok && k == key {
			c.lines[i] = key + "=" + value
			return
		}
	}
	c.lines = append(c.lines, key+"="+value)
}

// String renders the file contents.
func (c *Config) String() string {
	if len(c.lines) == 0 {
		return ""
	}
	return strings.Join(c.lines, "\n") + "\n"
}
