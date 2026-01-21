package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version information - set at build time
var (
	Version   = "1.0.0"
	BuildDate = "unknown"
	GitCommit = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Long:  "Print the version, build date, and git commit of the binaural CLI.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("binaural v%s\n", Version)
		fmt.Printf("Build date: %s\n", BuildDate)
		fmt.Printf("Git commit: %s\n", GitCommit)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
