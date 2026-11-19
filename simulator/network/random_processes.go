package network

import (
	"math"
	"math/rand"
	"time"

	"load-balancer/engine"
)

// BandwidthProcessConfig chooses an available rate for each virtual period.
type BandwidthProcessConfig struct {
	ValueProfile    string
	Interval        time.Duration
	IntervalProfile string
}

// LossProcessConfig alternates between good and bad periods, starting in good.
type LossProcessConfig struct {
	GoodLossRate        float64
	BadLossRate         float64
	GoodDuration        time.Duration
	GoodDurationProfile string
	BadDuration         time.Duration
	BadDurationProfile  string
}

// DuplicationConfig schedules one copy back into the same physical queue.
type DuplicationConfig struct {
	Probability  float64
	Delay        time.Duration
	DelayProfile string
}

// RandomBindings supplies already prepared samples and independently seeded streams.
// Callbacks draw only when work starts or a virtual process changes period.
type RandomBindings struct {
	SampleTravelTime        func() time.Duration
	SampleBandwidth         func() int64
	SampleBandwidthInterval func() time.Duration
	SampleGoodDuration      func() time.Duration
	SampleBadDuration       func() time.Duration
	DuplicationRNG          *rand.Rand
	SampleDuplicationDelay  func() time.Duration
}

type randomLinkState struct {
	configured     bool
	bindings       RandomBindings
	bandwidthSpec  BandwidthProcessConfig
	lossSpec       LossProcessConfig
	bandwidth      int64
	badPeriod      bool
	bandwidthEvent engine.EventID
	lossEvent      engine.EventID
	copyEvents     map[engine.EventID]struct{}
}

// ConfigureRandomness installs prepared callbacks after creation or a timeline edit.
// Unchanged processes retain their current sample and pending boundary.
func (l *Link) ConfigureRandomness(bindings RandomBindings) {
	if l.retired {
		return
	}
	validateRandomBindings(l.config, bindings)
	l.random.configured = true
	l.random.bindings = bindings

	if l.random.bandwidthSpec != l.config.BandwidthProcess {
		l.engine.Cancel(l.random.bandwidthEvent)
		l.random.bandwidthEvent = 0
		l.random.bandwidthSpec = l.config.BandwidthProcess
		l.random.bandwidth = 0
		if l.config.BandwidthProcess.ValueProfile != "" {
			l.changeBandwidthPeriod()
		}
	}
	if l.random.lossSpec != l.config.LossProcess {
		l.engine.Cancel(l.random.lossEvent)
		l.random.lossEvent = 0
		l.random.lossSpec = l.config.LossProcess
		l.random.badPeriod = false
		if l.config.LossProcess != (LossProcessConfig{}) {
			l.scheduleLossPeriod()
		}
	}
}

// A period changes the rate for future transmissions, not active serialization.
func (l *Link) changeBandwidthPeriod() {
	if l.retired {
		return
	}
	l.random.bandwidth = l.random.bindings.SampleBandwidth()
	interval := l.config.BandwidthProcess.Interval
	if l.random.bindings.SampleBandwidthInterval != nil {
		interval = l.random.bindings.SampleBandwidthInterval()
	}
	if interval <= 0 || l.random.bandwidth <= 0 || l.random.bandwidth > l.config.BandwidthBitsPerSecond {
		panic("network: prepared bandwidth process returned an invalid period or exceeded physical capacity")
	}
	// A queued packet starting at this boundary must see the new rate.
	l.random.bandwidthEvent = l.engine.ScheduleResourceAfter(interval, func() {
		l.random.bandwidthEvent = 0
		l.changeBandwidthPeriod()
	})
}

// Each good or bad duration is sampled once, when that period begins.
func (l *Link) scheduleLossPeriod() {
	config := l.config.LossProcess
	duration := config.GoodDuration
	sample := l.random.bindings.SampleGoodDuration
	if l.random.badPeriod {
		duration = config.BadDuration
		sample = l.random.bindings.SampleBadDuration
	}
	if sample != nil {
		duration = sample()
	}
	if duration <= 0 {
		panic("network: prepared loss period returned a nonpositive duration")
	}
	// Switch before a packet starts at the exact end of the previous period.
	l.random.lossEvent = l.engine.ScheduleResourceAfter(duration, func() {
		l.random.lossEvent = 0
		if l.retired {
			return
		}
		l.random.badPeriod = !l.random.badPeriod
		l.scheduleLossPeriod()
	})
}

func (l *Link) availableBandwidth() int64 {
	if l.config.BandwidthProcess.ValueProfile != "" && l.random.bandwidth > 0 {
		return l.random.bandwidth
	}
	return l.config.BandwidthBitsPerSecond
}

func (l *Link) effectiveLossRate() float64 {
	config := l.config.LossProcess
	if config == (LossProcessConfig{}) {
		return l.config.LossRate
	}
	if l.random.badPeriod {
		return config.BadLossRate
	}
	return config.GoodLossRate
}

// Plain scalar limits are checked before the world installs sampler callbacks.
func validateRandomLinkConfig(config Config) {
	if config.PacketTravelTimeProfile != "" && config.PacketTravelTime != 0 {
		panic("network: choose a scalar travel time or a profile")
	}
	bandwidth := config.BandwidthProcess
	if bandwidth != (BandwidthProcessConfig{}) {
		if bandwidth.ValueProfile == "" {
			panic("network: bandwidth process requires a value profile")
		}
		validatePeriod(bandwidth.Interval, bandwidth.IntervalProfile)
	}
	loss := config.LossProcess
	if loss != (LossProcessConfig{}) {
		validateProbability(loss.GoodLossRate)
		validateProbability(loss.BadLossRate)
		validatePeriod(loss.GoodDuration, loss.GoodDurationProfile)
		validatePeriod(loss.BadDuration, loss.BadDurationProfile)
	}
	validateProbability(config.Duplication.Probability)
	if config.Duplication.Delay < 0 ||
		(config.Duplication.DelayProfile != "" && config.Duplication.Delay != 0) {
		panic("network: duplication delay must be nonnegative and use only one value source")
	}
}

func validatePeriod(duration time.Duration, profile string) {
	if profile != "" && duration == 0 {
		return
	}
	if profile == "" && duration > 0 {
		return
	}
	panic("network: process period must use a positive scalar or a profile")
}

func validateProbability(value float64) {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1 {
		panic("network: probability must be finite and in 0..1")
	}
}

func validateRandomBindings(config Config, bindings RandomBindings) {
	if config.PacketTravelTimeProfile != "" && bindings.SampleTravelTime == nil {
		panic("network: travel profile requires a prepared sampler")
	}
	if config.BandwidthProcess.ValueProfile != "" && bindings.SampleBandwidth == nil {
		panic("network: bandwidth process requires a prepared sampler")
	}
	if config.BandwidthProcess.IntervalProfile != "" && bindings.SampleBandwidthInterval == nil {
		panic("network: bandwidth interval requires a prepared sampler")
	}
	if config.LossProcess.GoodDurationProfile != "" && bindings.SampleGoodDuration == nil {
		panic("network: good loss duration requires a prepared sampler")
	}
	if config.LossProcess.BadDurationProfile != "" && bindings.SampleBadDuration == nil {
		panic("network: bad loss duration requires a prepared sampler")
	}
	if config.Duplication.DelayProfile != "" && bindings.SampleDuplicationDelay == nil {
		panic("network: copy delay requires a prepared sampler")
	}
	if config.Duplication.Probability > 0 && config.Duplication.Probability < 1 && bindings.DuplicationRNG == nil {
		panic("network: duplication requires its own random source")
	}
}
