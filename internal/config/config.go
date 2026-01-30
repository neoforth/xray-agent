package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	Xray     XrayConfig     `json:"xray"`
	Users    UsersConfig    `json:"users"`
	Traffic  TrafficConfig  `json:"traffic"`
	Database DatabaseConfig `json:"database"`
}

type XrayConfig struct {
	BinaryPath          string        `json:"binary_path"`
	ConfigPath          string        `json:"config_path"`
	GRPCAddr            string        `json:"grpc_address"`
	Inbounds            []string      `json:"inbounds"`
	ForceRestartOnStart bool          `json:"force_restart_on_start"`
	StartTimeout        Duration `json:"start_timeout"`
	RestartDelay        Duration `json:"restart_delay"`
	MaxRestartAttempts  int           `json:"max_restart_attempts"`
}

type UsersConfig struct {
	EnableReconcile bool          `json:"enable_reconcile"`
	OnStart         bool          `json:"on_start"`
	SyncInterval    Duration `json:"sync_interval"`
	DefaultInbound  string        `json:"default_inbound"`
}

type TrafficConfig struct {
	CollectInterval Duration      `json:"collect_interval"`
	Multipliers     map[string]int64   `json:"multipliers"`
	EnforceLimit    bool               `json:"enforce_limit"`
}

type DatabaseConfig struct {
	DSN             string        `json:"dsn"`
	MaxOpenConns    int           `json:"max_open_conns"`
	MaxIdleConns    int           `json:"max_idle_conns"`
	ConnMaxLifetime Duration `json:"conn_max_lifetime"`
}

func Load(path string) (*Config, string, error) {
	if path == "" {
		exe, _ := os.Executable()
		path = filepath.Join(filepath.Dir(exe), "config.json")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, "", err
	}

	return &cfg, path, nil
}
