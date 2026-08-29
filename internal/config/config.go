package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
)

type Config struct {
	Port       int    `json:"port"`
	Secret     string `json:"secret"`      // 32 hex chars (16 raw bytes)
	SecretType string `json:"secret_type"` // "dd" or "ee"
	Domain     string `json:"domain"`      // fake-TLS domain (ee only)
}

func ConfigPath() string {
	switch runtime.GOOS {
	case "windows":
		base := os.Getenv("ProgramData")
		if base == "" {
			base = `C:\ProgramData`
		}
		return filepath.Join(base, "tg-mtproxy", "config.json")
	default:
		return "/etc/tg-mtproxy/config.json"
	}
}

// Load reads config from disk, creating a default one on first run.
func Load() (*Config, error) {
	path := ConfigPath()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		cfg := defaultConfig()
		_ = cfg.Save() // best-effort; we continue even if we can't write
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("config parse error: %w", err)
	}
	return &cfg, nil
}

func (c *Config) Save() error {
	path := ConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func (c *Config) SecretBytes() []byte {
	b, _ := hex.DecodeString(c.Secret)
	return b
}

func (c *Config) TelegramLink() string {
	ip := outboundIP()
	var sec string
	if c.SecretType == "ee" {
		sec = "ee" + c.Secret + hex.EncodeToString([]byte(c.Domain))
	} else {
		sec = "dd" + c.Secret
	}
	return fmt.Sprintf("https://t.me/proxy?server=%s&port=%d&secret=%s", ip, c.Port, sec)
}

func defaultConfig() *Config {
	secret := make([]byte, 16)
	rand.Read(secret)
	return &Config{
		Port:       1420,
		Secret:     hex.EncodeToString(secret),
		SecretType: "dd",
	}
}

// outboundIP returns the local IP used for outbound connections (best-effort).
func outboundIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "YOUR_SERVER_IP"
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).IP.String()
}
