package main

import "flag"

var (
	configPath        = flag.String("config", "", "path to config.json")
	versionFlag       = flag.Bool("version", false, "print version and exit")
	checkConfigOnly   = flag.Bool("check-config", false, "validate config and exit")
	printBehaviorOnly = flag.Bool("print-behavior", false, "print behavior summary and exit")
)

func parseCLI() {
	flag.Parse()
}
