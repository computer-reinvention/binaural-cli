package audio

import (
	"github.com/gopxl/beep/v2"
)

// Mixer combines multiple audio streamers into a single stereo output.
type Mixer struct {
	streamers []beep.Streamer
}

// NewMixer creates a new mixer with the given streamers.
func NewMixer(streamers ...beep.Streamer) *Mixer {
	return &Mixer{
		streamers: streamers,
	}
}

// Stream returns a beep.Streamer that mixes all input streamers.
func (m *Mixer) Stream() beep.Streamer {
	return beep.StreamerFunc(func(samples [][2]float64) (int, bool) {
		// Initialize samples to zero
		for i := range samples {
			samples[i][0] = 0
			samples[i][1] = 0
		}

		// Temporary buffer for each streamer
		buf := make([][2]float64, len(samples))

		allDone := true
		minN := len(samples)

		for _, streamer := range m.streamers {
			n, ok := streamer.Stream(buf)
			if ok {
				allDone = false
			}
			if n < minN {
				minN = n
			}

			// Mix the samples
			for i := 0; i < n; i++ {
				samples[i][0] += buf[i][0]
				samples[i][1] += buf[i][1]
			}
		}

		// Soft clip to prevent harsh distortion
		for i := 0; i < minN; i++ {
			samples[i][0] = softClip(samples[i][0])
			samples[i][1] = softClip(samples[i][1])
		}

		if allDone {
			return minN, false
		}
		return minN, true
	})
}

// softClip applies soft clipping to prevent harsh distortion.
// Uses a tanh-like curve for smooth saturation.
func softClip(sample float64) float64 {
	if sample > 1.0 {
		return 1.0 - (1.0 / (sample + 1.0))
	} else if sample < -1.0 {
		return -1.0 + (1.0 / (-sample + 1.0))
	}
	return sample
}

// Add adds a streamer to the mixer.
func (m *Mixer) Add(streamer beep.Streamer) {
	m.streamers = append(m.streamers, streamer)
}

// MixStreams is a convenience function to create a mixed stream from multiple streamers.
func MixStreams(streamers ...beep.Streamer) beep.Streamer {
	return NewMixer(streamers...).Stream()
}
