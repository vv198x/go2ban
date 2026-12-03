package config

import (
	"flag"
)

type flags struct {
	RunAsDaemon bool
	UnlockAll   bool
	ConfigFile  string
	Stats       bool
	JSON        bool
	StatsSocket string
	Verbose     bool
}

func ReadFlags() {
	cfgFile := flag.String("cfgFile", defaultCfgFile, "Path to file go2ban.conf")
	daemon := flag.Bool("d", defaultRunDaemon, "Run as daemon")
	clear := flag.Bool("clear", false, "Unlock all")
	stats := flag.Bool("stats", false, "Show running daemon statistics")
	jsonOutput := flag.Bool("json", false, "Print statistics as JSON")
	socket := flag.String("stats-socket", "/run/go2ban/stats.sock", "Local statistics socket")
	verbose := flag.Bool("verbose", false, "Log individual events (default: errors and lifecycle only)")

	flag.Parse()
	exportCfg.Flags.RunAsDaemon = *daemon
	exportCfg.Flags.ConfigFile = *cfgFile
	exportCfg.Flags.UnlockAll = *clear
	exportCfg.Flags.Stats = *stats
	exportCfg.Flags.JSON = *jsonOutput
	exportCfg.Flags.StatsSocket = *socket
	exportCfg.Flags.Verbose = *verbose
}
