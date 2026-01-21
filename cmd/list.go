package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/pankajgarkoti/binaural-cli/internal/presets"
)

var categoryFilter string

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available presets",
	Long: `List all available binaural beats presets.

Presets are organized by brainwave category:
  - Delta (0.5-4 Hz): Deep sleep, healing
  - Theta (4-8 Hz): Meditation, creativity
  - Alpha (8-13 Hz): Relaxation, calm focus
  - Beta (13-30 Hz): Concentration, alertness
  - Gamma (30-50 Hz): Peak cognition, insight

Examples:
  binaural list                    # Show all presets
  binaural list --category alpha   # Show only alpha presets
  binaural list -c theta           # Show only theta presets`,
	RunE: runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().StringVarP(&categoryFilter, "category", "c", "", "Filter by category (delta, theta, alpha, beta, gamma)")
}

func runList(cmd *cobra.Command, args []string) error {
	// Define category order
	categories := []presets.Category{
		presets.CategoryDelta,
		presets.CategoryTheta,
		presets.CategoryAlpha,
		presets.CategoryBeta,
		presets.CategoryGamma,
	}

	// Filter categories if specified
	if categoryFilter != "" {
		cat, ok := presets.ParseCategory(categoryFilter)
		if !ok {
			return fmt.Errorf("invalid category: %s\nValid categories: delta, theta, alpha, beta, gamma", categoryFilter)
		}
		categories = []presets.Category{cat}
	}

	fmt.Println()
	fmt.Println(" Binaural Beats Presets")
	fmt.Println(strings.Repeat("═", 70))

	for _, cat := range categories {
		catPresets := presets.GetByCategory(cat)
		if len(catPresets) == 0 {
			continue
		}

		info := presets.Categories[cat]
		fmt.Printf("\n %s (%s) - %s\n", info.Name, info.FreqRange, info.Description)
		fmt.Println(strings.Repeat("─", 70))

		// Table header
		fmt.Printf(" %-25s %8s %10s  %s\n", "NAME", "BEAT", "CARRIER", "DESCRIPTION")
		fmt.Println(strings.Repeat("─", 70))

		for _, p := range catPresets {
			fmt.Printf(" %-25s %6.1f Hz %7.0f Hz  %s\n",
				p.Name,
				p.BeatFreq,
				p.Carrier,
				p.Description,
			)
		}
	}

	fmt.Println()
	fmt.Println(strings.Repeat("═", 70))
	fmt.Printf(" Total: %d presets\n", len(presets.GetAll()))
	fmt.Println()
	fmt.Println(" Usage: binaural play <preset-name>")
	fmt.Println(" Example: binaural play alpha-relaxation")
	fmt.Println()

	return nil
}
