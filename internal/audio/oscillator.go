package audio

import (
	"math"
	"sync"

	"github.com/gopxl/beep/v2"
)

const SampleRate = beep.SampleRate(44100)

// Oscillator generates a sine wave at a given frequency.
// It is thread-safe and supports frequency changes during playback.
type Oscillator struct {
	mu        sync.RWMutex
	frequency float64
	phase     float64
	volume    float64
}

// NewOscillator creates a new sine wave oscillator at the given frequency.
func NewOscillator(frequency, volume float64) *Oscillator {
	return &Oscillator{
		frequency: frequency,
		volume:    volume,
	}
}

// Stream returns a beep.Streamer that generates the sine wave.
func (o *Oscillator) Stream() beep.Streamer {
	return beep.StreamerFunc(func(samples [][2]float64) (int, bool) {
		o.mu.RLock()
		freq := o.frequency
		vol := o.volume
		o.mu.RUnlock()

		for i := range samples {
			sample := math.Sin(2*math.Pi*o.phase) * vol
			samples[i][0] = sample
			samples[i][1] = sample

			o.mu.Lock()
			o.phase += freq / float64(SampleRate)
			if o.phase >= 1.0 {
				o.phase -= 1.0
			}
			o.mu.Unlock()
		}
		return len(samples), true
	})
}

// SetFrequency updates the oscillator frequency in a thread-safe manner.
func (o *Oscillator) SetFrequency(freq float64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.frequency = freq
}

// GetFrequency returns the current frequency.
func (o *Oscillator) GetFrequency() float64 {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.frequency
}

// SetVolume updates the oscillator volume in a thread-safe manner.
func (o *Oscillator) SetVolume(vol float64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.volume = vol
}

// GetVolume returns the current volume.
func (o *Oscillator) GetVolume() float64 {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.volume
}
