package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	backupchangelog "github.com/openact/appBackup/internal"
	"github.com/openact/kit/cli"
)

func main() {
	runFlag := flag.String("run", "", "backup job row ID or NAME")
	commonFlags := cli.RegisterCommonFlags()
	flag.Parse()

	configPath := filepath.Join(commonFlags.InputDir, "runsettings", "runsettings.yaml")
	if err := backupchangelog.Run(configPath, commonFlags.OutputDir, *runFlag); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
