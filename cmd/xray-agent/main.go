package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/neoforth/xray-agent/internal/agent"
	"github.com/neoforth/xray-agent/internal/config"
	"github.com/neoforth/xray-agent/internal/summary"
)

func main() {
	parseCLI()

	if *versionFlag {
		log.Printf("%s %s (%s)\n", AppName, Version, GitCommit)
		return
	}

	cfg, path, err := config.Load(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	if err := config.Validate(cfg); err != nil {
		log.Fatal(err)
	}

	if *checkConfigOnly {
		log.Println("✔ configuration is valid:", path)
		return
	}

	if *printBehaviorOnly {
		summary.Print(cfg, path, true)
		return
	}

	summary.Print(cfg, path, false)

	a := agent.New(agent.FromConfig(cfg))
	if err := a.Start(); err != nil {
		log.Fatal(err)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	a.Stop()
}
