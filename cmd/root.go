package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "binaural",
	Short: "Generate binaural beats for focus, relaxation, and meditation",
	Long: `Binaural Beats CLI - A tool for generating binaural beats with real-time playback.

Binaural beats work by playing slightly different frequencies in each ear.
Your brain perceives the difference as a rhythmic beat, which can influence
brainwave activity and mental states.

Use headphones for the best experience.

Examples:
  binaural play                     # Interactive preset selection
  binaural play alpha-relaxation    # Use a specific preset
  binaural play -c 200 -b 10        # Custom frequencies
  binaural list                     # Show all presets`,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
