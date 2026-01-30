package config

import "fmt"

func Validate(cfg *Config) error {
	if !cfg.Users.EnableReconcile {
		return fmt.Errorf("users.enable_reconcile must be true")
	}

	found := false
	for _, t := range cfg.Xray.Inbounds {
		if t == cfg.Users.DefaultInbound {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("default_inbound %s not in xray.inbounds", cfg.Users.DefaultInbound)
	}

	return nil
}
