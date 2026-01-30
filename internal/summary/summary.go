package summary

import (
	"fmt"

	"github.com/neoforth/xray-agent/internal/config"
)

func Print(cfg *config.Config, cfgPath string, dryRun bool) {
	fmt.Println("============================================================")
	fmt.Println("🚀 XRayAgent – Behavior Summary")
	fmt.Println("============================================================")
	fmt.Println()

	fmt.Println("[Instance]")
	fmt.Printf("  • Config file:        %s\n", cfgPath)
	fmt.Printf("  • Mode:               %s\n", mode(dryRun))
	fmt.Println()

	fmt.Println("[Xray]")
	fmt.Printf("  • Binary path:        %s\n", cfg.Xray.BinaryPath)
	fmt.Printf("  • Config path:        %s\n", cfg.Xray.ConfigPath)
	fmt.Printf("  • gRPC address:       %s\n", cfg.Xray.GRPCAddr)
	fmt.Printf("  • Force restart:      %v\n", cfg.Xray.ForceRestartOnStart)
	fmt.Println()

	fmt.Println("[User Reconciliation]")
	fmt.Printf("  • Enabled:            %v\n", cfg.Users.EnableReconcile)
	fmt.Printf("  • Reconcile on start: %v\n", cfg.Users.OnStart)
	fmt.Printf("  • Sync interval:      %s\n", cfg.Users.SyncInterval)
	fmt.Printf("  • User inbound src:   CONFIG ONLY\n")
	fmt.Printf("  • Default inbound:    %s\n", cfg.Users.DefaultInbound)
	fmt.Println()

	fmt.Println("[Traffic Accounting]")
	fmt.Printf("  • Collect interval:   %s\n", cfg.Traffic.CollectInterval)
	fmt.Printf("  • Enforce limit:      %v\n", cfg.Traffic.EnforceLimit)
	fmt.Printf("  • Multipliers:        %v\n", cfg.Traffic.Multipliers)
	fmt.Println()

	fmt.Println("============================================================")
}

func mode(dry bool) string {
	if dry {
		return "DRY-RUN (no process started)"
	}
	return "NORMAL"
}
