package agent

import (
	"time"

	"github.com/neoforth/xray-agent/internal/repository"
	"github.com/neoforth/xray-agent/internal/xray"
)

// Config is the fully-resolved runtime configuration for Agent.
// All decisions are flattened here; Agent should not depend on config.Config.
type Config struct {
	// Xray supervisor
	Supervisor xray.SupervisorConfig

	// User reconcile
	UserSyncInterval time.Duration
	ReconcileOnStart bool
	DefaultInbound   string

	// Traffic accounting
	TrafficInterval   time.Duration
	TrafficMultiplier int64
	EnforceTraffic    bool

	// Database
	DB repository.DBConfig
}
