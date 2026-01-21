package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/pankajgarkoti/binaural-cli/internal/presets"
)

// SelectPreset prompts the user to select a preset interactively.
func SelectPreset() (*presets.Preset, error) {
	reader := bufio.NewReader(os.Stdin)

	// Group presets by category
	categories := []presets.Category{
		presets.CategoryDelta,
		presets.CategoryTheta,
		presets.CategoryAlpha,
		presets.CategoryBeta,
		presets.CategoryGamma,
	}

	// Build indexed list
	var indexedPresets []*presets.Preset
	fmt.Println("\n Available Presets")
	fmt.Println(strings.Repeat("─", 60))

	index := 1
	for _, cat := range categories {
		catPresets := presets.GetByCategory(cat)
		if len(catPresets) == 0 {
			continue
		}

		info := presets.Categories[cat]
		fmt.Printf("\n %s (%s) - %s\n", info.Name, info.FreqRange, info.Description)
		fmt.Println(strings.Repeat("─", 40))

		for _, p := range catPresets {
			fmt.Printf("  [%2d] %-25s %.1f Hz beat @ %d Hz carrier\n",
				index, p.DisplayName, p.BeatFreq, int(p.Carrier))
			fmt.Printf("       %s\n", p.Description)
			indexedPresets = append(indexedPresets, p)
			index++
		}
	}

	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("\nEnter preset number (1-%d) or name: ", len(indexedPresets))

	input, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read input: %w", err)
	}
	input = strings.TrimSpace(input)

	// Try to parse as number
	if num, err := strconv.Atoi(input); err == nil {
		if num >= 1 && num <= len(indexedPresets) {
			return indexedPresets[num-1], nil
		}
		return nil, fmt.Errorf("invalid preset number: %d", num)
	}

	// Try to find by name
	preset, err := presets.Get(input)
	if err != nil {
		// Try partial match
		matches := presets.Search(input)
		if len(matches) == 1 {
			return matches[0], nil
		} else if len(matches) > 1 {
			fmt.Println("\nMultiple matches found:")
			for i, m := range matches {
				fmt.Printf("  [%d] %s\n", i+1, m.Name)
			}
			return nil, fmt.Errorf("ambiguous preset name: %s", input)
		}
		return nil, fmt.Errorf("preset not found: %s", input)
	}

	return preset, nil
}

// ConfirmPlay asks the user to confirm playback settings.
func ConfirmPlay(preset *presets.Preset) bool {
	reader := bufio.NewReader(os.Stdin)

	fmt.Printf("\n Starting: %s\n", preset.DisplayName)
	fmt.Printf(" Category: %s\n", presets.Categories[preset.Category].Name)
	fmt.Printf(" Beat: %.1f Hz | Carrier: %.0f Hz\n", preset.BeatFreq, preset.Carrier)
	fmt.Printf(" %s\n\n", preset.Description)
	fmt.Print("Press Enter to start (or 'q' to quit): ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	input = strings.TrimSpace(strings.ToLower(input))

	return input != "q" && input != "quit" && input != "exit"
}

// PrintSessionInfo displays session information during playback.
func PrintSessionInfo(carrier, beat, volume float64, noiseType string) {
	fmt.Println("\n Binaural Beats Session")
	fmt.Println(strings.Repeat("─", 40))
	fmt.Printf(" Carrier:  %.0f Hz\n", carrier)
	fmt.Printf(" Beat:     %.1f Hz\n", beat)
	fmt.Printf(" Volume:   %.0f%%\n", volume*100)
	if noiseType != "" {
		fmt.Printf(" Noise:    %s\n", noiseType)
	}
	fmt.Println(strings.Repeat("─", 40))
	fmt.Println(" Left ear:  ", int(carrier+beat/2), "Hz")
	fmt.Println(" Right ear: ", int(carrier-beat/2), "Hz")
	fmt.Println(strings.Repeat("─", 40))
	fmt.Println("\n Press Ctrl+C to stop")
	fmt.Println()
}

// PrintStatus prints the current session status.
func PrintStatus(elapsed, remaining string, carrier float64, swapped bool, migrationProgress float64) {
	statusLine := fmt.Sprintf("\r Elapsed: %s", elapsed)
	if remaining != "∞" {
		statusLine += fmt.Sprintf(" | Remaining: %s", remaining)
	}
	if migrationProgress > 0 && migrationProgress < 1 {
		statusLine += fmt.Sprintf(" | Migration: %.0f%%", migrationProgress*100)
	}
	if swapped {
		statusLine += " | Channels: Swapped"
	}
	// Pad with spaces to clear any previous longer output
	statusLine += strings.Repeat(" ", 20)
	fmt.Print(statusLine)
}

// ClearLine clears the current terminal line.
func ClearLine() {
	fmt.Print("\r" + strings.Repeat(" ", 80) + "\r")
}
