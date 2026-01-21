package effects

import (
	"sync"
	"time"

	"github.com/pankajgarkoti/binaural-cli/internal/audio"
)

// CarrierMigration smoothly transitions the carrier frequency over time.
type CarrierMigration struct {
	mu            sync.Mutex
	binaural      *audio.BinauralGenerator
	startFreq     float64
	endFreq       float64
	duration      time.Duration
	startTime     time.Time
	ticker        *time.Ticker
	done          chan struct{}
	running       bool
}

// NewCarrierMigration creates a new carrier migration effect.
func NewCarrierMigration(binaural *audio.BinauralGenerator, targetFreq float64, duration time.Duration) *CarrierMigration {
	return &CarrierMigration{
		binaural:  binaural,
		startFreq: binaural.GetCarrier(),
		endFreq:   targetFreq,
		duration:  duration,
		done:      make(chan struct{}),
	}
}

// Start begins the carrier migration.
func (c *CarrierMigration) Start() {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return
	}
	c.running = true
	c.startTime = time.Now()
	c.ticker = time.NewTicker(50 * time.Millisecond) // Update every 50ms
	c.mu.Unlock()

	go c.run()
}

// run executes the migration loop.
func (c *CarrierMigration) run() {
	defer func() {
		c.mu.Lock()
		c.running = false
		if c.ticker != nil {
			c.ticker.Stop()
		}
		c.mu.Unlock()
	}()

	for {
		select {
		case <-c.done:
			return
		case <-c.ticker.C:
			c.mu.Lock()
			elapsed := time.Since(c.startTime)
			progress := elapsed.Seconds() / c.duration.Seconds()

			if progress >= 1.0 {
				// Migration complete
				c.binaural.SetCarrier(c.endFreq)
				c.mu.Unlock()
				return
			}

			// Linear interpolation
			currentFreq := c.startFreq + (c.endFreq-c.startFreq)*progress
			c.binaural.SetCarrier(currentFreq)
			c.mu.Unlock()
		}
	}
}

// Stop stops the carrier migration.
func (c *CarrierMigration) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running {
		close(c.done)
	}
}

// IsRunning returns true if migration is in progress.
func (c *CarrierMigration) IsRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

// Progress returns the current migration progress (0.0 to 1.0).
func (c *CarrierMigration) Progress() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.running {
		if c.binaural.GetCarrier() == c.endFreq {
			return 1.0
		}
		return 0.0
	}
	elapsed := time.Since(c.startTime)
	progress := elapsed.Seconds() / c.duration.Seconds()
	if progress > 1.0 {
		return 1.0
	}
	return progress
}

// CurrentFrequency returns the current carrier frequency during migration.
func (c *CarrierMigration) CurrentFrequency() float64 {
	return c.binaural.GetCarrier()
}

// TargetFrequency returns the target carrier frequency.
func (c *CarrierMigration) TargetFrequency() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.endFreq
}
