package tcp_test

import (
	packetmodel "load-balancer/internal/network/packet"
	"time"

	"load-balancer/engine"

	tcpsender "load-balancer/internal/network/protocols/tcp/sender"
)

// A local source drives public endpoint exchanges without a host workload.
type testPayloadSource struct {
	remaining int
	gap       time.Duration
	endTime   time.Duration
	readyAt   time.Duration
	withinRun bool
}

func newTestSender(e *engine.Engine) *tcpsender.Sender {
	return tcpsender.NewSender(e, packetmodel.ClientKey{
		SrcIP: packetmodel.MustParseIPv4("10.0.0.1"), SrcPort: 1000,
		DstIP: packetmodel.MustParseIPv4("10.0.0.2"), DstPort: 80, Protocol: packetmodel.TCP,
	})
}

func newTestPayloadSource(e *engine.Engine, bytes int, gap time.Duration) *testPayloadSource {
	return &testPayloadSource{remaining: bytes, gap: gap, endTime: e.EndTime()}
}

func (source *testPayloadSource) Start(now time.Duration) {
	source.withinRun = source.gap <= source.endTime-now
	if source.withinRun {
		source.readyAt = now + source.gap
	}
}

func (source *testPayloadSource) RemainingBytes() int { return source.remaining }
func (source *testPayloadSource) NextSendAt() (time.Duration, bool) {
	return source.readyAt, source.withinRun
}
func (source *testPayloadSource) Sent(bytes int, now time.Duration) {
	source.remaining -= bytes
	source.Start(now)
}

var _ tcpsender.PayloadSource = (*testPayloadSource)(nil)
