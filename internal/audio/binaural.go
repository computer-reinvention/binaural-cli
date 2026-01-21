package audio

import (
	"math"
	"sync"

	"github.com/gopxl/beep/v2"
)

// BinauralGenerator creates stereo binaural beats by playing slightly different
// frequencies in each ear. The brain perceives the difference as a beat frequency.
type BinauralGenerator struct {
	mu             sync.RWMutex
	carrier        float64 // Base carrier frequency
	beatFreq       float64 // Binaural beat frequency
	volume         float64
	leftPhase      float64
	rightPhase     float64
	swapped        bool // For channel swap effect
	swapCrossfade  float64
	targetSwapped  bool
	crossfadeSpeed float64
}

// NewBinauralGenerator creates a new binaural beat generator.
// Left ear receives carrier + beat/2, right ear receives carrier - beat/2.
func NewBinauralGenerator(carrier, beatFreq, volume float64) *BinauralGenerator {
	return &BinauralGenerator{
		carrier:        carrier,
		beatFreq:       beatFreq,
		volume:         volume,
		crossfadeSpeed: 0.0001, // Smooth crossfade for channel swap
	}
}

// Stream returns a beep.Streamer that generates stereo binaural beats.
func (b *BinauralGenerator) Stream() beep.Streamer {
	return beep.StreamerFunc(func(samples [][2]float64) (int, bool) {
		b.mu.RLock()
		carrier := b.carrier
		beat := b.beatFreq
		vol := b.volume
		swapped := b.swapped
		targetSwapped := b.targetSwapped
		crossfade := b.swapCrossfade
		crossfadeSpeed := b.crossfadeSpeed
		b.mu.RUnlock()

		leftFreq := carrier + beat/2
		rightFreq := carrier - beat/2

		for i := range samples {
			leftSample := math.Sin(2*math.Pi*b.leftPhase) * vol
			rightSample := math.Sin(2*math.Pi*b.rightPhase) * vol

			// Handle channel swap with crossfade
			if targetSwapped != swapped || crossfade > 0 && crossfade < 1 {
				// Update crossfade progress
				if targetSwapped && crossfade < 1 {
					crossfade += crossfadeSpeed
					if crossfade > 1 {
						crossfade = 1
					}
				} else if !targetSwapped && crossfade > 0 {
					crossfade -= crossfadeSpeed
					if crossfade < 0 {
						crossfade = 0
					}
				}

				// Equal-power crossfade using sine/cosine curves
				fadeOut := math.Cos(crossfade * math.Pi / 2)
				fadeIn := math.Sin(crossfade * math.Pi / 2)

				// Blend between normal and swapped channels
				normalLeft := leftSample
				normalRight := rightSample
				swappedLeft := rightSample
				swappedRight := leftSample

				samples[i][0] = normalLeft*fadeOut + swappedLeft*fadeIn
				samples[i][1] = normalRight*fadeOut + swappedRight*fadeIn

				// Update swapped state when crossfade completes
				if crossfade >= 1 {
					swapped = true
				} else if crossfade <= 0 {
					swapped = false
				}
			} else if swapped {
				samples[i][0] = rightSample
				samples[i][1] = leftSample
			} else {
				samples[i][0] = leftSample
				samples[i][1] = rightSample
			}

			// Update phases
			b.mu.Lock()
			b.leftPhase += leftFreq / float64(SampleRate)
			b.rightPhase += rightFreq / float64(SampleRate)
			if b.leftPhase >= 1.0 {
				b.leftPhase -= 1.0
			}
			if b.rightPhase >= 1.0 {
				b.rightPhase -= 1.0
			}
			b.swapCrossfade = crossfade
			b.swapped = swapped
			b.mu.Unlock()
		}
		return len(samples), true
	})
}

// SetCarrier updates the carrier frequency.
func (b *BinauralGenerator) SetCarrier(carrier float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.carrier = carrier
}

// GetCarrier returns the current carrier frequency.
func (b *BinauralGenerator) GetCarrier() float64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.carrier
}

// SetBeatFrequency updates the beat frequency.
func (b *BinauralGenerator) SetBeatFrequency(beat float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.beatFreq = beat
}

// GetBeatFrequency returns the current beat frequency.
func (b *BinauralGenerator) GetBeatFrequency() float64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.beatFreq
}

// SetVolume updates the volume.
func (b *BinauralGenerator) SetVolume(vol float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.volume = vol
}

// GetVolume returns the current volume.
func (b *BinauralGenerator) GetVolume() float64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.volume
}

// SwapChannels initiates a channel swap with crossfade.
func (b *BinauralGenerator) SwapChannels() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.targetSwapped = !b.targetSwapped
}

// IsSwapped returns whether channels are currently swapped.
func (b *BinauralGenerator) IsSwapped() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.swapped
}

// GetLeftFrequency returns the current left channel frequency.
func (b *BinauralGenerator) GetLeftFrequency() float64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.carrier + b.beatFreq/2
}

// GetRightFrequency returns the current right channel frequency.
func (b *BinauralGenerator) GetRightFrequency() float64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.carrier - b.beatFreq/2
}
