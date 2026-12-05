package sender

import (
	"testing"
	"time"

	"load-balancer/engine"
	"load-balancer/internal/network/protocols/tcp"
)

// Repeated MSS changes keep implicit startup defaults aligned with the selected MSS.
// Supplying a congestion configuration explicitly retains its experimental IW instead.
func TestMSSChangesDistinguishDefaultAndExplicitInitialWindow(t *testing.T) {
	c := newTestSender(engine.New(time.Second))
	for _, mss := range []int{1460, 8960, tcp.MaxMSSBytes, 1024} {
		c.SetMSSBytes(mss)
		want := uint64(tcp.DefaultInitialWindowSegments(mss)) * uint64(mss)
		state := c.GetCongestionState()
		if state.CongestionWindowBytes != want || state.SlowStartThresholdBytes < 2*uint64(mss) || c.congestionConfigExplicit {
			t.Fatalf("MSS=%d: implicit config=%+v explicit=%v", mss, state, c.congestionConfigExplicit)
		}
	}
	config := tcp.DefaultCongestionConfig()
	config.InitialWindowSegments = 8
	c.SetCongestionConfig(config)
	for _, mss := range []int{1460, 8960, 1024} {
		c.SetMSSBytes(mss)
		if got := c.GetCongestionState().CongestionWindowBytes; got != 8*uint64(mss) || !c.congestionConfigExplicit {
			t.Fatalf("MSS=%d: explicit IW changed to %d bytes", mss, got)
		}
	}
}
