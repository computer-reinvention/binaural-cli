package effects

import (
	"sync"
	"time"

	"github.com/pankajgarkoti/binaural-cli/internal/audio"
)

// ChannelSwapper periodically swaps the left and right channels.
type ChannelSwapper struct {
	mu       sync.Mutex
	binaural *audio.BinauralGenerator
	interval time.Duration
	ticker   *time.Ticker
	done     chan struct{}
	running  bool
	swapCount int
}

// NewChannelSwapper creates a new channel swapper effect.
func NewChannelSwapper(binaural *audio.BinauralGenerator, interval time.Duration) *ChannelSwapper {
	return &ChannelSwapper{
		binaural: binaural,
		interval: interval,
		done:     make(chan struct{}),
	}
}

// Start begins the periodic channel swapping.
func (c *ChannelSwapper) Start() {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return
	}
	c.running = true
	c.ticker = time.NewTicker(c.interval)
	c.mu.Unlock()

	go c.run()
}

// run executes the swap loop.
func (c *ChannelSwapper) run() {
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
			c.binaural.SwapChannels()
			c.swapCount++
			c.mu.Unlock()
		}
	}
}

// Stop stops the channel swapping.
func (c *ChannelSwapper) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running {
		close(c.done)
	}
}

// IsRunning returns true if channel swapping is active.
func (c *ChannelSwapper) IsRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

// SwapCount returns the number of swaps performed.
func (c *ChannelSwapper) SwapCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.swapCount
}

// IsSwapped returns whether channels are currently swapped.
func (c *ChannelSwapper) IsSwapped() bool {
	return c.binaural.IsSwapped()
}

// SetInterval changes the swap interval.
func (c *ChannelSwapper) SetInterval(interval time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.interval = interval
	if c.running && c.ticker != nil {
		c.ticker.Reset(interval)
	}
}

// GetInterval returns the current swap interval.
func (c *ChannelSwapper) GetInterval() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.interval
}
