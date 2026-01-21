package audio

import (
	"sync"
	"time"

	"github.com/gopxl/beep/v2"
)

// Envelope applies fade-in and fade-out to an audio stream.
type Envelope struct {
	mu            sync.RWMutex
	streamer      beep.Streamer
	fadeInSamples int
	fadeOutSamples int
	totalSamples  int // 0 for infinite
	position      int
	volume        float64
	fadingOut     bool
	fadeOutStart  int
}

// NewEnvelope creates an envelope wrapper around a streamer.
// fadeIn and fadeOut are durations, duration is the total playback length (0 for infinite).
func NewEnvelope(streamer beep.Streamer, fadeIn, fadeOut, duration time.Duration) *Envelope {
	fadeInSamples := int(fadeIn.Seconds() * float64(SampleRate))
	fadeOutSamples := int(fadeOut.Seconds() * float64(SampleRate))
	totalSamples := 0
	if duration > 0 {
		totalSamples = int(duration.Seconds() * float64(SampleRate))
	}

	return &Envelope{
		streamer:       streamer,
		fadeInSamples:  fadeInSamples,
		fadeOutSamples: fadeOutSamples,
		totalSamples:   totalSamples,
		volume:         1.0,
	}
}

// Stream returns a beep.Streamer that applies the envelope.
func (e *Envelope) Stream() beep.Streamer {
	return beep.StreamerFunc(func(samples [][2]float64) (int, bool) {
		e.mu.Lock()
		defer e.mu.Unlock()

		n, ok := e.streamer.Stream(samples)

		for i := 0; i < n; i++ {
			pos := e.position + i
			var gain float64 = 1.0

			// Fade-in phase
			if e.fadeInSamples > 0 && pos < e.fadeInSamples {
				gain = float64(pos) / float64(e.fadeInSamples)
			}

			// Fade-out phase
			if e.fadingOut && e.fadeOutSamples > 0 {
				fadeOutPos := pos - e.fadeOutStart
				if fadeOutPos >= 0 {
					remaining := float64(e.fadeOutSamples - fadeOutPos)
					if remaining <= 0 {
						gain = 0
					} else {
						gain *= remaining / float64(e.fadeOutSamples)
					}
				}
			} else if e.totalSamples > 0 && e.fadeOutSamples > 0 {
				// Check if we should start fading out
				fadeOutStart := e.totalSamples - e.fadeOutSamples
				if pos >= fadeOutStart {
					remaining := float64(e.totalSamples - pos)
					gain *= remaining / float64(e.fadeOutSamples)
				}
			}

			// Apply gain with master volume
			gain *= e.volume
			samples[i][0] *= gain
			samples[i][1] *= gain
		}

		e.position += n

		// Check if we've reached the end
		if e.totalSamples > 0 && e.position >= e.totalSamples {
			return n, false
		}

		// Check if manual fade-out has completed
		if e.fadingOut && e.fadeOutSamples > 0 {
			fadeOutPos := e.position - e.fadeOutStart
			if fadeOutPos >= e.fadeOutSamples {
				return n, false
			}
		}

		return n, ok
	})
}

// TriggerFadeOut starts the fade-out process for graceful shutdown.
func (e *Envelope) TriggerFadeOut() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.fadingOut {
		e.fadingOut = true
		e.fadeOutStart = e.position
	}
}

// IsFadingOut returns true if fade-out has been triggered.
func (e *Envelope) IsFadingOut() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.fadingOut
}

// SetVolume sets the master volume.
func (e *Envelope) SetVolume(vol float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.volume = vol
}

// GetVolume returns the current master volume.
func (e *Envelope) GetVolume() float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.volume
}

// Position returns the current sample position.
func (e *Envelope) Position() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.position
}

// Duration returns the elapsed time.
func (e *Envelope) Duration() time.Duration {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return time.Duration(float64(e.position) / float64(SampleRate) * float64(time.Second))
}
