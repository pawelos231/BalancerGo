package integration_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"load-balancer/internal/experiment/execution"
	scenariomodels "load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/simulation"
	"load-balancer/internal/results/metrics"
	"load-balancer/internal/results/recording"
	"load-balancer/internal/test-support"
)

type memoryHistory struct {
	config        metrics.Config
	records       []metrics.Record
	full          bool
	blockedChecks int
}

func (sink *memoryHistory) Config() metrics.Config { return sink.config }
func (sink *memoryHistory) CanCollect() bool {
	if sink.blockedChecks > 0 {
		sink.blockedChecks--
		return false
	}
	return !sink.full
}
func (*memoryHistory) HistoryClosed() bool { return false }
func (sink *memoryHistory) Pressure() float64 {
	if sink.full {
		return 1
	}
	return 0
}
func (sink *memoryHistory) Offer(record metrics.Record) bool {
	if sink.full {
		return false
	}
	encoded, err := metrics.EncodeRecord(record)
	if err != nil {
		panic(err)
	}
	var detached metrics.Record
	if err := json.Unmarshal(encoded, &detached); err != nil {
		panic(err)
	}
	sink.records = append(sink.records, detached)
	return true
}

func sampledWorld(t *testing.T, input scenariomodels.Scenario, sink *memoryHistory) (*simulation.World, error) {
	t.Helper()
	world := testsupport.NewWorld(testsupport.Compile(t, input))
	var observers []execution.Observer
	var sampler *recording.Sampler
	if sink != nil {
		sampler = recording.NewSampler(world, sink)
		observers = append(observers, sampler)
	}
	err := execution.RunWorld(context.Background(), world, nil, observers...)
	if sampler != nil {
		sampler.Complete()
	}
	return world, err
}

// History disabled, enabled, or full must leave TCP, event IDs and the final
// event-limit failure at the same virtual time.
func TestHistoryDoesNotChangeModel(t *testing.T) {
	for _, maxEvents := range []uint64{100_000, 17} {
		input := testsupport.Scenario()
		input.Fixed.Execution.MaxEvents = maxEvents
		var previous *simulation.World
		var previousError string
		for _, mode := range []string{"off", "record", "full"} {
			var sink *memoryHistory
			if mode != "off" {
				sink = &memoryHistory{config: metrics.DefaultConfig(), full: mode == "full"}
				sink.config.History.LoadBalancer.EveryVirtualSeconds = .003
			}
			world, err := sampledWorld(t, input, sink)
			message := ""
			if err != nil {
				message = err.Error()
			}
			if previous != nil {
				if world.Now() != previous.Now() || world.EventsExecuted() != previous.EventsExecuted() ||
					world.Info().Payload != previous.Info().Payload || message != previousError {
					t.Fatalf("mode %s changed model: now=%s events=%d payload=%+v error=%s", mode, world.Now(), world.EventsExecuted(), world.Info().Payload, message)
				}
				var before, after []simulation.ClientObservation
				previous.VisitClients(func(client simulation.ClientObservation) { before = append(before, client) })
				world.VisitClients(func(client simulation.ClientObservation) { after = append(after, client) })
				if !reflect.DeepEqual(before, after) {
					t.Fatalf("mode %s changed client state", mode)
				}
			}
			previous, previousError = world, message
		}
	}
}

// A client's entire lifetime fits between periodic 1-second samples. Birth and
// end still exist, and FIN/TIME_WAIT does not stretch its payload duration.
func TestShortClientBoundariesAndFrozenTransfer(t *testing.T) {
	input := testsupport.Scenario()
	input.Fixed.TCP.Close.MSL = testsupport.Pointer(time.Millisecond)
	input.Fixed.Workload.Defaults.Bytes = 1024
	sink := &memoryHistory{config: metrics.DefaultConfig()}
	sink.config.History.Clients = &metrics.Section{
		EveryVirtualSeconds: 1, Fields: []string{"confirmedPayloadBytes"},
	}
	world, err := sampledWorld(t, input, sink)
	if err != nil {
		t.Fatal(err)
	}
	starts, ends, transfers := 0, 0, 0
	for _, record := range sink.records {
		if sample := record.Sample; sample != nil {
			if sample.SampleKind == metrics.SampleClientStart {
				starts++
			}
			if sample.SampleKind == metrics.SampleClientEnd {
				ends++
			}
			continue
		}
		transfer := record.Transfer
		transfers++
		if transfer.BackendID == "" || transfer.Outcome != "succeeded" ||
			transfer.PayloadDurationNanoseconds == nil || transfer.ConnectionLifetimeNanoseconds == nil ||
			*transfer.PayloadDurationNanoseconds >= *transfer.ConnectionLifetimeNanoseconds {
			t.Fatalf("missing phase or backend attribution: %+v", transfer)
		}
	}
	if starts != 2 || ends != 2 || transfers != 2 || world.Info().ClosedClients != 2 {
		t.Fatalf("boundaries/transfer records = %d/%d/%d", starts, ends, transfers)
	}
}

// Sampling t=0 must see every same-time birth, never half the model timestamp.
func TestPeriodicObservationFollowsWholeTimestamp(t *testing.T) {
	sink := &memoryHistory{config: metrics.DefaultConfig()}
	if _, err := sampledWorld(t, testsupport.Scenario(), sink); err != nil {
		t.Fatal(err)
	}
	for _, record := range sink.records {
		if sample := record.Sample; sample != nil && sample.EndpointKind == metrics.KindLoadBalancer && sample.VirtualTimeNanoseconds == 0 {
			if sample.Values["activeClients"] != "2" {
				t.Fatalf("partial timestamp: %+v", sample)
			}
			return
		}
	}
	t.Fatal("missing t=0 aggregate")
}

// One busy buffer check during final capture may skip that client, but must
// still give the next client a chance to record its completed transfer.
func TestFinalCaptureContinuesAfterTransientBufferPressure(t *testing.T) {
	config := metrics.DefaultConfig()
	config.History = metrics.History{}
	sink := &memoryHistory{config: config, blockedChecks: 1}
	if _, err := sampledWorld(t, testsupport.Scenario(), sink); err != nil {
		t.Fatal(err)
	}
	if len(sink.records) != 1 || sink.records[0].Transfer == nil {
		t.Fatalf("transient pressure skipped the entire remaining tail: %+v", sink.records)
	}
}

// Stopping between two births at t=0 must not label that partial state as a
// regular periodic observation. The first client's lifecycle record is valid.
func TestEventLimitDoesNotPublishPartialPeriodicTimestamp(t *testing.T) {
	input := testsupport.Scenario()
	input.Fixed.Execution.MaxEvents = 1
	sink := &memoryHistory{config: metrics.DefaultConfig()}
	if _, err := sampledWorld(t, input, sink); err == nil {
		t.Fatal("expected model event limit")
	}
	for _, record := range sink.records {
		if sample := record.Sample; sample != nil && sample.SampleKind == metrics.SamplePeriodic {
			t.Fatalf("partial timestamp was sampled: %+v", sample)
		}
	}
}
