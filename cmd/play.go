package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/pankajgarkoti/binaural-cli/internal/audio"
	"github.com/pankajgarkoti/binaural-cli/internal/cli"
	"github.com/pankajgarkoti/binaural-cli/internal/presets"
	"github.com/pankajgarkoti/binaural-cli/internal/session"
)

var (
	carrier     float64
	beat        float64
	volume      float64
	duration    time.Duration
	fadeIn      time.Duration
	fadeOut     time.Duration
	noiseType   string
	noiseLevel  float64
	migrateTo   float64
	channelSwap time.Duration
)

var playCmd = &cobra.Command{
	Use:   "play [preset]",
	Short: "Play binaural beats",
	Long: `Play binaural beats with optional preset or custom frequencies.

Without arguments, launches interactive preset selection.
With a preset name, plays that preset directly.
With custom flags, plays with those specific settings.

Examples:
  binaural play                          # Interactive mode
  binaural play alpha-relaxation         # Use preset
  binaural play -c 200 -b 10             # Custom: 200Hz carrier, 10Hz beat
  binaural play theta -d 30m             # Preset with 30 min duration
  binaural play -c 200 -b 6 -n pink      # With pink noise
  binaural play beta --migrate-to 150    # Carrier migration
  binaural play alpha --channel-swap 5m  # Swap channels every 5 min`,
	Args: cobra.MaximumNArgs(1),
	RunE: runPlay,
}

func init() {
	rootCmd.AddCommand(playCmd)

	playCmd.Flags().Float64VarP(&carrier, "carrier", "c", 200, "Carrier frequency in Hz")
	playCmd.Flags().Float64VarP(&beat, "beat", "b", 10, "Beat frequency in Hz")
	playCmd.Flags().Float64VarP(&volume, "volume", "V", 0.7, "Volume (0.0-1.0)")
	playCmd.Flags().DurationVarP(&duration, "duration", "d", 0, "Session duration (e.g., 30m, 1h)")
	playCmd.Flags().DurationVar(&fadeIn, "fade-in", 5*time.Second, "Fade-in duration")
	playCmd.Flags().DurationVar(&fadeOut, "fade-out", 10*time.Second, "Fade-out duration")
	playCmd.Flags().StringVarP(&noiseType, "noise", "n", "", "Noise type: white, pink, brown")
	playCmd.Flags().Float64Var(&noiseLevel, "noise-level", 0.3, "Noise volume (0.0-1.0)")
	playCmd.Flags().Float64Var(&migrateTo, "migrate-to", 0, "Target carrier frequency for migration")
	playCmd.Flags().DurationVar(&channelSwap, "channel-swap", 0, "Interval for channel swaps")
}

func runPlay(cmd *cobra.Command, args []string) error {
	// Validate inputs
	if err := validateInputs(); err != nil {
		return err
	}

	// Build session config
	config := session.DefaultConfig()
	config.Volume = volume
	config.Duration = duration
	config.FadeIn = fadeIn
	config.FadeOut = fadeOut
	config.NoiseType = audio.ParseNoiseType(noiseType)
	config.NoiseLevel = noiseLevel
	config.MigrateTo = migrateTo
	config.ChannelSwap = channelSwap

	// Determine if using preset
	var preset *presets.Preset
	var err error

	if len(args) > 0 {
		// Preset specified as argument
		preset, err = presets.Get(args[0])
		if err != nil {
			return fmt.Errorf("preset not found: %s\nUse 'binaural list' to see available presets", args[0])
		}
		config.Preset = preset
	} else if !cmd.Flags().Changed("carrier") && !cmd.Flags().Changed("beat") {
		// No preset and no custom frequencies - interactive mode
		preset, err = cli.SelectPreset()
		if err != nil {
			return err
		}
		if !cli.ConfirmPlay(preset) {
			fmt.Println("Cancelled.")
			return nil
		}
		config.Preset = preset
	} else {
		// Custom frequencies provided
		config.Carrier = carrier
		config.BeatFreq = beat
	}

	// Apply preset values if preset is set
	if config.Preset != nil {
		// Allow flag overrides for preset
		if !cmd.Flags().Changed("carrier") {
			config.Carrier = config.Preset.Carrier
		} else {
			config.Carrier = carrier
		}
		if !cmd.Flags().Changed("beat") {
			config.BeatFreq = config.Preset.BeatFreq
		} else {
			config.BeatFreq = beat
		}
	}

	// Display session info
	cli.PrintSessionInfo(config.Carrier, config.BeatFreq, config.Volume, noiseType)

	// Setup signal handling
	ctx, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\n\n Stopping session...")
		cancel()
	}()

	// Create and start session
	sess := session.New(config)
	if err := sess.Start(ctx); err != nil {
		return fmt.Errorf("failed to start session: %w", err)
	}

	// Status display loop
	statusTicker := time.NewTicker(500 * time.Millisecond)
	defer statusTicker.Stop()

	for {
		select {
		case <-sess.Done():
			cli.ClearLine()
			fmt.Println(" Session complete.")
			return nil
		case <-statusTicker.C:
			status := sess.GetStatus()
			cli.PrintStatus(
				status.FormatElapsed(),
				status.FormatRemaining(),
				status.Carrier,
				status.ChannelsSwapped,
				status.MigrationProgress,
			)
		}
	}
}

func validateInputs() error {
	if carrier < 20 || carrier > 1000 {
		return fmt.Errorf("carrier frequency must be between 20 and 1000 Hz")
	}
	if beat < 0.5 || beat > 50 {
		return fmt.Errorf("beat frequency must be between 0.5 and 50 Hz")
	}
	if volume < 0 || volume > 1 {
		return fmt.Errorf("volume must be between 0.0 and 1.0")
	}
	if noiseLevel < 0 || noiseLevel > 1 {
		return fmt.Errorf("noise level must be between 0.0 and 1.0")
	}
	if noiseType != "" && noiseType != "white" && noiseType != "pink" && noiseType != "brown" {
		return fmt.Errorf("noise type must be one of: white, pink, brown")
	}
	if migrateTo != 0 && (migrateTo < 20 || migrateTo > 1000) {
		return fmt.Errorf("migration target frequency must be between 20 and 1000 Hz")
	}
	if migrateTo != 0 && duration == 0 {
		return fmt.Errorf("carrier migration requires a duration (use --duration)")
	}
	return nil
}
