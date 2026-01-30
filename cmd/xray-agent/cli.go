package main

import "flag"

var (
	configPath        string
	versionFlag       bool
	checkConfigOnly   bool
	printBehaviorOnly bool
)

func parseCLI() {
	flag.StringVar(&configPath, "config", "", "path to config.json")
	flag.BoolVar(&versionFlag, "version", false, "print version and exit")
	flag.BoolVar(&checkConfigOnly, "check-config", false, "validate config and exit")
	flag.BoolVar(&printBehaviorOnly, "print-behavior", false, "print behavior summary and exit")
	flag.Parse()
}
