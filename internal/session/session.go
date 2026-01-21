package session

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/pankajgarkoti/binaural-cli/internal/audio"
	"github.com/pankajgarkoti/binaural-cli/internal/effects"
	"github.com/pankajgarkoti/binaural-cli/internal/presets"
)

// Config holds the session configuration.
type Config struct {
	Carrier        float64
	BeatFreq       float64
	Volume         float64
	Duration       time.Duration // 0 for infinite
	FadeIn         time.Duration
	FadeOut        time.Duration
	NoiseType      audio.NoiseType
	NoiseLevel     float64
	MigrateTo      float64 // 0 for no migration
	ChannelSwap    time.Duration // 0 for no swap
	Preset         *presets.Preset
}

// DefaultConfig returns default session configuration.
func DefaultConfig() *Config {
	return &Config{
		Carrier:    200,
		BeatFreq:   10,
		Volume:     0.7,
		Duration:   0,
		FadeIn:     5 * time.Second,
		FadeOut:    10 * time.Second,
		NoiseType:  audio.NoiseNone,
		NoiseLevel: 0.3,
	}
}

// Session manages a binaural beats playback session.
type Session struct {
	mu             sync.Mutex
	config         *Config
	binaural       *audio.BinauralGenerator
	noise          *audio.NoiseGenerator
	envelope       *audio.Envelope
	migration      *effects.CarrierMigration
	channelSwapper *effects.ChannelSwapper
	ctrl           *beep.Ctrl
	done           chan struct{}
	running        bool
}

// New creates a new session with the given configuration.
func New(config *Config) *Session {
	if config == nil {
		config = DefaultConfig()
	}

	// Apply preset values if preset is set
	if config.Preset != nil {
		config.Carrier = config.Preset.Carrier
		config.BeatFreq = config.Preset.BeatFreq
	}

	return &Session{
		config: config,
		done:   make(chan struct{}),
	}
}

// Start begins the binaural beats session.
func (s *Session) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("session already running")
	}
	s.running = true
	s.mu.Unlock()

	// Initialize speaker
	err := speaker.Init(audio.SampleRate, audio.SampleRate.N(time.Second/10))
	if err != nil {
		return fmt.Errorf("failed to initialize speaker: %w", err)
	}

	// Create binaural generator
	s.binaural = audio.NewBinauralGenerator(
		s.config.Carrier,
		s.config.BeatFreq,
		s.config.Volume,
	)

	// Create noise generator if needed
	var noiseStream beep.Streamer
	if s.config.NoiseType != audio.NoiseNone && s.config.NoiseLevel > 0 {
		s.noise = audio.NewNoiseGenerator(s.config.NoiseType, s.config.NoiseLevel)
		noiseStream = s.noise.Stream()
	}

	// Create mixed stream
	var mainStream beep.Streamer
	if noiseStream != nil {
		mainStream = audio.MixStreams(s.binaural.Stream(), noiseStream)
	} else {
		mainStream = s.binaural.Stream()
	}

	// Wrap with envelope for fade-in/out
	s.envelope = audio.NewEnvelope(mainStream, s.config.FadeIn, s.config.FadeOut, s.config.Duration)

	// Create control for pause/stop
	s.ctrl = &beep.Ctrl{Streamer: s.envelope.Stream(), Paused: false}

	// Start playback
	speaker.Play(s.ctrl)

	// Start carrier migration if configured
	if s.config.MigrateTo > 0 && s.config.Duration > 0 {
		s.migration = effects.NewCarrierMigration(s.binaural, s.config.MigrateTo, s.config.Duration)
		s.migration.Start()
	}

	// Start channel swapper if configured
	if s.config.ChannelSwap > 0 {
		s.channelSwapper = effects.NewChannelSwapper(s.binaural, s.config.ChannelSwap)
		s.channelSwapper.Start()
	}

	// Wait for completion or cancellation
	go s.monitor(ctx)

	return nil
}

// monitor watches for session completion or cancellation.
func (s *Session) monitor(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.Stop()
			return
		case <-s.done:
			return
		case <-ticker.C:
			// Check if playback has naturally ended
			speaker.Lock()
			paused := s.ctrl.Paused
			speaker.Unlock()

			// If we have a duration and envelope has finished fading out
			if s.config.Duration > 0 && s.envelope.Duration() >= s.config.Duration {
				s.Stop()
				return
			}
			_ = paused
		}
	}
}

// Stop gracefully stops the session with fade-out.
func (s *Session) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	// Stop effects
	if s.migration != nil {
		s.migration.Stop()
	}
	if s.channelSwapper != nil {
		s.channelSwapper.Stop()
	}

	// Trigger fade-out
	if s.envelope != nil {
		s.envelope.TriggerFadeOut()
	}

	// Wait for fade-out to complete
	if s.config.FadeOut > 0 {
		time.Sleep(s.config.FadeOut + 500*time.Millisecond)
	}

	// Stop speaker
	speaker.Clear()

	s.running = false
	close(s.done)
}

// Pause pauses the session.
func (s *Session) Pause() {
	speaker.Lock()
	s.ctrl.Paused = true
	speaker.Unlock()
}

// Resume resumes a paused session.
func (s *Session) Resume() {
	speaker.Lock()
	s.ctrl.Paused = false
	speaker.Unlock()
}

// IsPaused returns true if the session is paused.
func (s *Session) IsPaused() bool {
	speaker.Lock()
	defer speaker.Unlock()
	return s.ctrl.Paused
}

// IsRunning returns true if the session is running.
func (s *Session) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// SetVolume adjusts the volume during playback.
func (s *Session) SetVolume(vol float64) {
	if s.binaural != nil {
		s.binaural.SetVolume(vol)
	}
}

// GetStatus returns the current session status.
func (s *Session) GetStatus() Status {
	s.mu.Lock()
	defer s.mu.Unlock()

	status := Status{
		Running:   s.running,
		Carrier:   s.config.Carrier,
		BeatFreq:  s.config.BeatFreq,
		Volume:    s.config.Volume,
		NoiseType: s.config.NoiseType,
	}

	if s.envelope != nil {
		status.Elapsed = s.envelope.Duration()
	}
	if s.binaural != nil {
		status.Carrier = s.binaural.GetCarrier()
	}
	if s.config.Duration > 0 {
		status.Duration = s.config.Duration
		status.Remaining = s.config.Duration - status.Elapsed
		if status.Remaining < 0 {
			status.Remaining = 0
		}
	}
	if s.channelSwapper != nil {
		status.ChannelsSwapped = s.channelSwapper.IsSwapped()
	}
	if s.migration != nil {
		status.MigrationProgress = s.migration.Progress()
	}

	return status
}

// Done returns a channel that closes when the session ends.
func (s *Session) Done() <-chan struct{} {
	return s.done
}

// Status holds the current session status.
type Status struct {
	Running           bool
	Elapsed           time.Duration
	Duration          time.Duration
	Remaining         time.Duration
	Carrier           float64
	BeatFreq          float64
	Volume            float64
	NoiseType         audio.NoiseType
	ChannelsSwapped   bool
	MigrationProgress float64
}

// FormatElapsed returns the elapsed time as a formatted string.
func (st Status) FormatElapsed() string {
	return formatDuration(st.Elapsed)
}

// FormatRemaining returns the remaining time as a formatted string.
func (st Status) FormatRemaining() string {
	if st.Duration == 0 {
		return "∞"
	}
	return formatDuration(st.Remaining)
}

// formatDuration formats a duration as HH:MM:SS or MM:SS.
func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second

	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}
