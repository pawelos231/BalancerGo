package network

import (
	"math"
	"math/rand"
	"time"

	"load-balancer/engine"
)

// ProfileID identifies a prepared random profile within one simulation.
// Zero means no profile; names are kept in the scenario rather than on every link.
type ProfileID uint8

// BandwidthProcessConfig chooses an available rate for each virtual period.
type BandwidthProcessConfig struct {
	Interval        time.Duration
	ValueProfile    ProfileID
	IntervalProfile ProfileID
}

// LossProcessConfig alternates between good and bad periods, starting in good.
type LossProcessConfig struct {
	GoodLossRate        float64
	BadLossRate         float64
	GoodDuration        time.Duration
	BadDuration         time.Duration
	GoodDurationProfile ProfileID
	BadDurationProfile  ProfileID
}

// DuplicationConfig schedules one copy back into the same physical queue.
type DuplicationConfig struct {
	Probability  float64
	Delay        time.Duration
	DelayProfile ProfileID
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
	bindings       RandomBindings
	lossSpec       LossProcessConfig
	bandwidthSpec  BandwidthProcessConfig
	bandwidth      int64
	bandwidthEvent engine.EventID
	lossEvent      engine.EventID
	copyEvents     map[engine.EventID]duplicateContext
	configured     bool
	badPeriod      bool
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
		if l.config.BandwidthProcess.ValueProfile != 0 {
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
	l.random.bandwidthEvent = l.engine.ScheduleResourceAfter(interval, l, linkBandwidthEvent)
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
	l.random.lossEvent = l.engine.ScheduleResourceAfter(duration, l, linkLossEvent)
}

func (l *Link) availableBandwidth() int64 {
	if l.config.BandwidthProcess.ValueProfile != 0 && l.random.bandwidth > 0 {
		return l.random.bandwidth
	}
	return l.config.BandwidthBitsPerSecond
}

func (l *Link) effectiveLossRate() float64 {
	// Validation requires a good-period duration or profile when the process is enabled.
	if l.config.LossProcess.GoodDuration == 0 && l.config.LossProcess.GoodDurationProfile == 0 {
		return l.config.LossRate
	}
	if l.random.badPeriod {
		return l.config.LossProcess.BadLossRate
	}
	return l.config.LossProcess.GoodLossRate
}

// Plain scalar limits are checked before the world installs sampler callbacks.
func validateRandomLinkConfig(config Config) {
	if config.PacketTravelTimeProfile != 0 && config.PacketTravelTime != 0 {
		panic("network: choose a scalar travel time or a profile")
	}
	bandwidth := config.BandwidthProcess
	if bandwidth != (BandwidthProcessConfig{}) {
		if bandwidth.ValueProfile == 0 {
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
		(config.Duplication.DelayProfile != 0 && config.Duplication.Delay != 0) {
		panic("network: duplication delay must be nonnegative and use only one value source")
	}
}

func validatePeriod(duration time.Duration, profile ProfileID) {
	if profile != 0 && duration == 0 {
		return
	}
	if profile == 0 && duration > 0 {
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
	if config.PacketTravelTimeProfile != 0 && bindings.SampleTravelTime == nil {
		panic("network: travel profile requires a prepared sampler")
	}
	if config.BandwidthProcess.ValueProfile != 0 && bindings.SampleBandwidth == nil {
		panic("network: bandwidth process requires a prepared sampler")
	}
	if config.BandwidthProcess.IntervalProfile != 0 && bindings.SampleBandwidthInterval == nil {
		panic("network: bandwidth interval requires a prepared sampler")
	}
	if config.LossProcess.GoodDurationProfile != 0 && bindings.SampleGoodDuration == nil {
		panic("network: good loss duration requires a prepared sampler")
	}
	if config.LossProcess.BadDurationProfile != 0 && bindings.SampleBadDuration == nil {
		panic("network: bad loss duration requires a prepared sampler")
	}
	if config.Duplication.DelayProfile != 0 && bindings.SampleDuplicationDelay == nil {
		panic("network: copy delay requires a prepared sampler")
	}
	if config.Duplication.Probability > 0 && config.Duplication.Probability < 1 && bindings.DuplicationRNG == nil {
		panic("network: duplication requires its own random source")
	}
}
