# Binaural Beats CLI

A command-line tool for generating binaural beats with real-time playback, presets, and advanced audio features.

## What are Binaural Beats?

Binaural beats are an auditory illusion created when two slightly different frequencies are played in each ear. Your brain perceives the difference as a rhythmic beat, which can influence brainwave activity and mental states.

**Use headphones for the best experience.**

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/pankajgarkoti/binaural-cli.git
cd binaural-cli

# Build
go build -o binaural .

# Install globally (optional)
go install .
```

### Requirements

- Go 1.21 or later
- Audio output device

## Usage

### Basic Commands

```bash
# Interactive preset selection
binaural play

# Play a specific preset
binaural play alpha-relaxation

# Custom frequencies
binaural play --carrier 200 --beat 10

# List all presets
binaural list

# Show help
binaural --help
```

### Play Command Options

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--carrier` | `-c` | 200 | Carrier frequency (Hz) |
| `--beat` | `-b` | 10 | Beat frequency (Hz) |
| `--volume` | `-V` | 0.7 | Volume (0.0-1.0) |
| `--duration` | `-d` | infinite | Session length (e.g., 30m, 1h) |
| `--fade-in` | | 5s | Fade-in time |
| `--fade-out` | | 10s | Fade-out time |
| `--noise` | `-n` | none | Noise type: white, pink, brown |
| `--noise-level` | | 0.3 | Noise volume (0.0-1.0) |
| `--migrate-to` | | - | Target carrier frequency |
| `--channel-swap` | | - | Interval for L/R channel swaps |

### Examples

```bash
# 30-minute alpha session
binaural play alpha-relaxation --duration 30m

# Custom frequencies with pink noise
binaural play --carrier 220 --beat 6 --noise pink

# Carrier migration over 1 hour session
binaural play theta-meditation --duration 1h --migrate-to 150

# Channel swapping every 5 minutes
binaural play beta-focus --channel-swap 5m --duration 30m

# Low volume with brown noise
binaural play delta-deep-sleep --volume 0.5 --noise brown --noise-level 0.2
```

## Presets

### Delta (0.5-4 Hz) - Deep Sleep

| Name | Beat | Carrier | Purpose |
|------|------|---------|---------|
| `delta-deep-sleep` | 2.0 Hz | 150 Hz | Restorative sleep |
| `delta-healing` | 1.5 Hz | 180 Hz | Healing/regeneration |

### Theta (4-8 Hz) - Meditation

| Name | Beat | Carrier | Purpose |
|------|------|---------|---------|
| `theta-meditation` | 6.0 Hz | 200 Hz | Deep meditation |
| `theta-creativity` | 5.5 Hz | 220 Hz | Creative visualization |
| `theta-learning` | 7.5 Hz | 190 Hz | Memory retention |

### Alpha (8-13 Hz) - Relaxation

| Name | Beat | Carrier | Purpose |
|------|------|---------|---------|
| `alpha-relaxation` | 10.0 Hz | 200 Hz | Calm, relaxed state |
| `alpha-light-meditation` | 9.0 Hz | 210 Hz | Stress relief |
| `alpha-calm-focus` | 11.0 Hz | 250 Hz | Relaxed focus |

### Beta (13-30 Hz) - Focus

| Name | Beat | Carrier | Purpose |
|------|------|---------|---------|
| `beta-focus` | 18.0 Hz | 300 Hz | Concentration |
| `beta-alertness` | 15.0 Hz | 280 Hz | Wakefulness |
| `beta-problem-solving` | 20.0 Hz | 320 Hz | Analytical thinking |

### Gamma (30-50 Hz) - Peak Performance

| Name | Beat | Carrier | Purpose |
|------|------|---------|---------|
| `gamma-insight` | 40.0 Hz | 400 Hz | Peak cognition |
| `gamma-memory` | 35.0 Hz | 380 Hz | Memory consolidation |

## Features

### Noise Generation

Add background noise to mask environmental sounds:

- **White noise**: Equal energy across all frequencies
- **Pink noise**: 1/f spectrum, sounds more natural (Voss-McCartney algorithm)
- **Brown noise**: Deeper, more bass-heavy

### Carrier Migration

Smoothly transition the carrier frequency over the session duration:

```bash
binaural play theta --duration 1h --migrate-to 150
```

### Channel Swapping

Periodically swap left and right channels with smooth crossfades:

```bash
binaural play beta-focus --channel-swap 5m
```

### Fade In/Out

Gradual volume transitions for comfortable listening:

```bash
binaural play alpha --fade-in 10s --fade-out 30s
```

## How It Works

The binaural beat is created by the frequency difference between the left and right ears:

- **Left ear**: carrier + beat/2
- **Right ear**: carrier - beat/2

For example, with a 200 Hz carrier and 10 Hz beat:
- Left ear receives 205 Hz
- Right ear receives 195 Hz
- Brain perceives a 10 Hz binaural beat

## Controls

- **Ctrl+C**: Gracefully stop the session (triggers fade-out)

## Technical Details

- **Sample Rate**: 44100 Hz
- **Audio Library**: gopxl/beep v2
- **CLI Framework**: spf13/cobra

## License

MIT License
