# CLAUDE.md

This file provides guidance for AI assistants working with this codebase.

## Project Overview

Binaural Beats CLI is a Go application that generates binaural beats for focus, relaxation, and meditation. It uses real-time audio synthesis with the gopxl/beep library.

## Build & Run

```bash
# Build
go build -o binaural .

# Run
./binaural play alpha-relaxation --duration 30m
./binaural list
./binaural --help
```

## Project Structure

```
binaural-cli/
├── cmd/                    # CLI commands (cobra)
│   ├── root.go            # Root command, app description
│   ├── play.go            # Play command with all audio flags
│   ├── list.go            # List presets command
│   └── version.go         # Version info
├── internal/
│   ├── audio/             # Core audio generation
│   │   ├── oscillator.go  # Thread-safe sine wave generator
│   │   ├── binaural.go    # Stereo binaural beat generator
│   │   ├── noise.go       # White/pink/brown noise generators
│   │   ├── mixer.go       # Audio stream mixer
│   │   └── envelope.go    # Fade-in/fade-out volume control
│   ├── effects/           # Audio effects
│   │   ├── migration.go   # Carrier frequency migration over time
│   │   └── channelswap.go # Periodic L/R channel swapping
│   ├── presets/           # Preset management
│   │   ├── presets.go     # Registry pattern for presets
│   │   └── brainwaves.go  # Default preset definitions
│   ├── session/           # Session orchestration
│   │   └── session.go     # Manages playback lifecycle
│   └── cli/               # CLI utilities
│       └── interactive.go # Interactive preset selection
└── main.go                # Entry point
```

## Key Concepts

### Binaural Beat Generation
- Left ear: `carrier + beat/2`
- Right ear: `carrier - beat/2`
- Brain perceives the difference as the beat frequency

### Audio Pipeline
```
Binaural Generator → Mixer → Envelope → Speaker
Noise Generator ────┘
```

### Thread Safety
- Oscillators use `sync.RWMutex` for safe frequency updates during playback
- This enables carrier migration without audio glitches

### Sample Rate
- Fixed at 44100 Hz (defined in `internal/audio/oscillator.go`)

## Adding New Presets

Edit `internal/presets/brainwaves.go`:

```go
Register(&Preset{
    Name:        "my-preset",
    DisplayName: "My Preset",
    Category:    CategoryAlpha,
    BeatFreq:    10.0,
    Carrier:     200,
    Description: "Description here",
})
```

## Adding New Commands

1. Create `cmd/mycommand.go`
2. Define cobra command
3. Register in `init()` with `rootCmd.AddCommand(myCmd)`

## Dependencies

- `github.com/gopxl/beep/v2` - Audio playback and synthesis
- `github.com/spf13/cobra` - CLI framework

## Testing Audio

```bash
# Quick 5-second test
./binaural play alpha-relaxation --duration 5s --fade-in 1s --fade-out 1s

# Test with noise
./binaural play --carrier 200 --beat 6 --noise pink --duration 5s

# Test channel swap
./binaural play beta-focus --channel-swap 2s --duration 6s

# Test carrier migration
./binaural play theta-meditation --migrate-to 150 --duration 5s
```

## Common Modifications

### Change default volume
Edit `cmd/play.go`: flag default for `--volume`

### Change default fade times
Edit `cmd/play.go`: flag defaults for `--fade-in` and `--fade-out`

### Change sample rate
Edit `internal/audio/oscillator.go`: `SampleRate` constant

### Add new noise type
Edit `internal/audio/noise.go`: add to `NoiseType` enum and implement generator
