package config

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
)

type Config struct {
	mu           sync.RWMutex
	path         string
	Bot          BotConfig          `json:"bot"`
	Owner        OwnerConfig        `json:"owner"`
	Session      SessionConfig      `json:"session"`
	Sticker      StickerConfig      `json:"sticker"`
	Energi       EnergiConfig       `json:"energi"`
	Features     FeaturesConfig     `json:"features"`
	Registration RegistrationConfig `json:"registration"`
	APIKeys      APIKeysConfig      `json:"api_keys"`
	Donasi       DonasiConfig       `json:"donasi"`
	Messages     MessagesConfig     `json:"messages"`
}

type BotConfig struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Developer string `json:"developer"`
	Prefix    string `json:"prefix"`
	Mode      string `json:"mode"` // "public" or "self"
	Website   string `json:"website"`
	GroupLink string `json:"group_link"`
}

type OwnerConfig struct {
	Name    string   `json:"name"`
	Numbers []string `json:"numbers"`
}

type SessionConfig struct {
	DBPath         string `json:"db_path"`
	UsePairingCode bool   `json:"use_pairing_code"`
	PairingNumber  string `json:"pairing_number"`
}

type StickerConfig struct {
	Packname string `json:"packname"`
	Author   string `json:"author"`
}

type EnergiConfig struct {
	Enabled bool `json:"enabled"`
	Default int  `json:"default"`
	Premium int  `json:"premium"`
	Owner   int  `json:"owner"`
}

type FeaturesConfig struct {
	AntiCall        bool `json:"anti_call"`
	BlockIfCall     bool `json:"block_if_call"`
	AutoTyping      bool `json:"auto_typing"`
	AutoRead        bool `json:"auto_read"`
	LogMessage      bool `json:"log_message"`
	DailyLimitReset bool `json:"daily_limit_reset"`
}

type RegistrationConfig struct {
	Enabled      bool `json:"enabled"`
	RewardKoin   int  `json:"reward_koin"`
	RewardEnergi int  `json:"reward_energi"`
	RewardExp    int  `json:"reward_exp"`
}

type APIKeysConfig struct {
	Gemini string `json:"gemini"`
	OpenAI string `json:"openai"`
}

type DonasiConfig struct {
	Dana    string `json:"dana"`
	Gopay   string `json:"gopay"`
	Ovo     string `json:"ovo"`
	Saweria string `json:"saweria"`
}

type MessagesConfig struct {
	Wait           string `json:"wait"`
	Success        string `json:"success"`
	Error          string `json:"error"`
	OwnerOnly      string `json:"owner_only"`
	PremiumOnly    string `json:"premium_only"`
	GroupOnly      string `json:"group_only"`
	PrivateOnly    string `json:"private_only"`
	AdminOnly      string `json:"admin_only"`
	BotAdminOnly   string `json:"bot_admin_only"`
	Cooldown       string `json:"cooldown"`
	EnergiExceeded string `json:"energi_exceeded"`
	Banned         string `json:"banned"`
	RejectCall     string `json:"reject_call"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{path: path}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	if cfg.Bot.Prefix == "" {
		cfg.Bot.Prefix = "."
	}
	if cfg.Bot.Mode == "" {
		cfg.Bot.Mode = "public"
	}
	if cfg.Session.DBPath == "" {
		cfg.Session.DBPath = "session/nekonyan.db"
	}
	return cfg, nil
}

func (c *Config) Save() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.path == "" {
		c.path = "config.json"
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, data, 0644)
}

func (c *Config) IsOwnerNumber(num string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	clean := NormalizePhone(num)
	for _, n := range c.Owner.Numbers {
		if NormalizePhone(n) == clean && clean != "" {
			return true
		}
	}
	return false
}

func (c *Config) SetMode(mode string) {
	c.mu.Lock()
	c.Bot.Mode = mode
	c.mu.Unlock()
	_ = c.Save()
}

func (c *Config) GetMode() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Bot.Mode
}

func (c *Config) SetPrefix(prefix string) {
	c.mu.Lock()
	c.Bot.Prefix = prefix
	c.mu.Unlock()
	_ = c.Save()
}

func (c *Config) GetPrefix() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Bot.Prefix
}

func NormalizePhone(s string) string {
	if idx := strings.Index(s, "@"); idx != -1 {
		s = s[:idx]
	}
	if idx := strings.Index(s, ":"); idx != -1 {
		s = s[:idx]
	}
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if strings.HasPrefix(out, "0") {
		out = "62" + out[1:]
	}
	return out
}
