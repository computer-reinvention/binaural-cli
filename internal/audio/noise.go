package audio

import (
	"math/rand"
	"sync"

	"github.com/gopxl/beep/v2"
)

// NoiseType represents the type of noise to generate.
type NoiseType string

const (
	NoiseNone  NoiseType = ""
	NoiseWhite NoiseType = "white"
	NoisePink  NoiseType = "pink"
	NoiseBrown NoiseType = "brown"
)

// NoiseGenerator generates various types of noise.
type NoiseGenerator struct {
	mu       sync.RWMutex
	noiseType NoiseType
	volume   float64

	// Pink noise state (Voss-McCartney algorithm)
	pinkRows   [16]float64
	pinkRunSum float64
	pinkIndex  int

	// Brown noise state
	brownLast float64
}

// NewNoiseGenerator creates a new noise generator.
func NewNoiseGenerator(noiseType NoiseType, volume float64) *NoiseGenerator {
	ng := &NoiseGenerator{
		noiseType: noiseType,
		volume:    volume,
	}

	// Initialize pink noise rows
	for i := range ng.pinkRows {
		ng.pinkRows[i] = rand.Float64()*2 - 1
		ng.pinkRunSum += ng.pinkRows[i]
	}

	return ng
}

// Stream returns a beep.Streamer that generates noise.
func (n *NoiseGenerator) Stream() beep.Streamer {
	return beep.StreamerFunc(func(samples [][2]float64) (int, bool) {
		n.mu.RLock()
		noiseType := n.noiseType
		vol := n.volume
		n.mu.RUnlock()

		if noiseType == NoiseNone || vol == 0 {
			// Fill with silence
			for i := range samples {
				samples[i][0] = 0
				samples[i][1] = 0
			}
			return len(samples), true
		}

		for i := range samples {
			var sample float64

			switch noiseType {
			case NoiseWhite:
				sample = n.generateWhite()
			case NoisePink:
				sample = n.generatePink()
			case NoiseBrown:
				sample = n.generateBrown()
			}

			sample *= vol
			samples[i][0] = sample
			samples[i][1] = sample
		}

		return len(samples), true
	})
}

// generateWhite generates a white noise sample.
func (n *NoiseGenerator) generateWhite() float64 {
	return rand.Float64()*2 - 1
}

// generatePink generates a pink noise sample using the Voss-McCartney algorithm.
// This creates 1/f noise with 16 running sum rows.
func (n *NoiseGenerator) generatePink() float64 {
	n.mu.Lock()
	defer n.mu.Unlock()

	// Find the number of trailing zeros in the index
	// This determines which rows to update
	k := n.pinkIndex
	n.pinkIndex++
	if n.pinkIndex >= 65536 {
		n.pinkIndex = 0
	}

	// Count trailing zeros
	numZeros := 0
	for i := 0; i < 16; i++ {
		if (k & (1 << i)) != 0 {
			break
		}
		numZeros++
	}

	// Update the appropriate row
	if numZeros < 16 {
		n.pinkRunSum -= n.pinkRows[numZeros]
		newRand := rand.Float64()*2 - 1
		n.pinkRows[numZeros] = newRand
		n.pinkRunSum += newRand
	}

	// Add white noise and normalize
	white := rand.Float64()*2 - 1
	return (n.pinkRunSum + white) / 17.0 // Normalize by number of sources
}

// generateBrown generates a brown noise sample (random walk).
func (n *NoiseGenerator) generateBrown() float64 {
	n.mu.Lock()
	defer n.mu.Unlock()

	// Random walk with step limiting
	step := rand.Float64()*0.2 - 0.1
	n.brownLast += step

	// Clamp to prevent drift
	if n.brownLast > 1.0 {
		n.brownLast = 1.0
	} else if n.brownLast < -1.0 {
		n.brownLast = -1.0
	}

	return n.brownLast
}

// SetVolume sets the noise volume.
func (n *NoiseGenerator) SetVolume(vol float64) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.volume = vol
}

// GetVolume returns the current volume.
func (n *NoiseGenerator) GetVolume() float64 {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.volume
}

// SetNoiseType changes the noise type.
func (n *NoiseGenerator) SetNoiseType(noiseType NoiseType) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.noiseType = noiseType
}

// GetNoiseType returns the current noise type.
func (n *NoiseGenerator) GetNoiseType() NoiseType {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.noiseType
}

// ParseNoiseType converts a string to NoiseType.
func ParseNoiseType(s string) NoiseType {
	switch s {
	case "white":
		return NoiseWhite
	case "pink":
		return NoisePink
	case "brown":
		return NoiseBrown
	default:
		return NoiseNone
	}
}
