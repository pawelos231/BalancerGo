package controlplane

// thresholdState keeps the hysteresis regime and its two consecutive-sample streaks.
type thresholdState struct {
	highStreak int
	lowStreak  int
	reduced    bool
}

// step retains the regime inside the band but breaks both consecutive streaks.
func (state *thresholdState) step(high, low bool, highSamples, lowSamples int) {
	switch {
	case high:
		state.lowStreak = 0
		state.highStreak = min(state.highStreak+1, highSamples)
		if state.highStreak == highSamples {
			state.reduced = true
		}
	case low:
		state.highStreak = 0
		state.lowStreak = min(state.lowStreak+1, lowSamples)
		if state.lowStreak == lowSamples {
			state.reduced = false
		}
	default:
		state.highStreak, state.lowStreak = 0, 0
	}
}
