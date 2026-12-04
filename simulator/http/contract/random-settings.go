package contract

import "time"

// Link process definitions retain configured profiles independently of current samples.
// Durations stay in virtual nanoseconds, just as in the admitted scenario document.
type BandwidthProcessConfig struct {
	ValueProfile    string        `json:"valueProfile"`
	Interval        time.Duration `json:"intervalNanoseconds"`
	IntervalProfile string        `json:"intervalProfile,omitempty"`
}

type LossProcessConfig struct {
	GoodLossRate        float64       `json:"goodLossRate"`
	BadLossRate         float64       `json:"badLossRate"`
	GoodDuration        time.Duration `json:"goodDurationNanoseconds"`
	GoodDurationProfile string        `json:"goodDurationProfile,omitempty"`
	BadDuration         time.Duration `json:"badDurationNanoseconds"`
	BadDurationProfile  string        `json:"badDurationProfile,omitempty"`
}

type DuplicationConfig struct {
	Probability  float64       `json:"probability"`
	Delay        time.Duration `json:"delayNanoseconds"`
	DelayProfile string        `json:"delayProfile,omitempty"`
}
