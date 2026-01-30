package agent

import (
	"time"

	"github.com/neoforth/xray-agent/internal/config"
	"github.com/neoforth/xray-agent/internal/repository"
	"github.com/neoforth/xray-agent/internal/xray"
)

// FromConfig converts the global config.Config into agent.Config,
// flattening and resolving all runtime parameters.
//
// All behavioral decisions must already be made here.
// Agent should NOT read config.Config directly.
func FromConfig(cfg *config.Config) Config {
	return Config{
		// Xray supervisor
		Supervisor: xray.SupervisorConfig{
			BinaryPath:          cfg.Xray.BinaryPath,
			ConfigPath:          cfg.Xray.ConfigPath,
			GRPCAddress:         cfg.Xray.GRPCAddr,
			ForceRestartOnStart: cfg.Xray.ForceRestartOnStart,
			StartTimeout:        time.Duration(cfg.Xray.StartTimeout),
			RestartDelay:        time.Duration(cfg.Xray.RestartDelay),
			MaxRestartAttempts: cfg.Xray.MaxRestartAttempts,
		},

		// User reconcile
		UserSyncInterval: time.Duration(cfg.Users.SyncInterval),
		ReconcileOnStart: cfg.Users.OnStart,
		DefaultInbound:   cfg.Users.DefaultInbound,

		// Traffic accounting
		TrafficInterval:   time.Duration(cfg.Traffic.CollectInterval),
		TrafficMultiplier: cfg.Traffic.Multipliers[cfg.Users.DefaultInbound],
		EnforceTraffic:    cfg.Traffic.EnforceLimit,

		// Database
		DB: repository.DBConfig{
			DSN:             cfg.Database.DSN,
			MaxOpenConns:    cfg.Database.MaxOpenConns,
			MaxIdleConns:    cfg.Database.MaxIdleConns,
			ConnMaxLifetime: time.Duration(cfg.Database.ConnMaxLifetime),
		},
	}
}
