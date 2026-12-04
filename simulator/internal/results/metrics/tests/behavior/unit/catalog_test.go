package metrics_test

import (
	"testing"

	"load-balancer/internal/results/metrics"
)

func TestCatalogueKindsUnitsAndMetadataAreDetached(t *testing.T) {
	common := []string{
		"txBytes", "rxBytes", "droppedPacketsNetwork", "offeredPacketsNetwork",
		"queuePackets", "networkQueueWaitNanoseconds",
	}
	for _, kind := range []string{metrics.KindLoadBalancer, metrics.KindBackend, metrics.KindClient} {
		available := make(map[string]metrics.Field)
		for _, field := range metrics.FieldsForKind(kind) {
			if _, duplicate := available[field.Name]; duplicate {
				t.Fatalf("duplicate field %s for %s", field.Name, kind)
			}
			available[field.Name] = field
			if field.Unit == "" || field.Description == "" || field.ValueType == "" {
				t.Errorf("incomplete field metadata: %+v", field)
			}
		}
		for _, name := range common {
			if _, ok := available[name]; !ok {
				t.Errorf("%s missing common field %s", kind, name)
			}
		}
		_, hasActiveClients := available["activeClients"]
		if hasActiveClients != (kind == metrics.KindLoadBalancer) {
			t.Errorf("activeClients must be available only for the load balancer, got kind %s", kind)
		}
	}
	checks := []struct {
		name       string
		unit       string
		valueType  string
		cumulative bool
		kind       string
	}{
		{"cpuUtilization", "percent", metrics.ValuePercentage, false, metrics.KindLoadBalancer},
		{"activeClients", "clients", metrics.ValueUint64, false, metrics.KindLoadBalancer},
		{"cpuQueueWaitNanoseconds", "nanoseconds", metrics.ValueUint64, true, metrics.KindBackend},
		{"cwndBytes", "bytes", metrics.ValueUint64, false, metrics.KindClient},
		{"dataACKPendingNanoseconds", "nanoseconds", metrics.ValueInt64, true, metrics.KindClient},
		{"appliedWeight", "weight", metrics.ValueFloat64, false, metrics.KindBackend},
	}
	for _, check := range checks {
		field, ok := metrics.FieldInfo(check.name)
		if !ok || field.Unit != check.unit || field.ValueType != check.valueType || field.Cumulative != check.cumulative {
			t.Errorf("unexpected metadata for %s: %+v", check.name, field)
		}
		found := false
		for _, kind := range field.Kinds {
			found = found || kind == check.kind
		}
		if !found {
			t.Errorf("%s unavailable for %s", check.name, check.kind)
		}
	}
	if _, ok := metrics.FieldInfo("uniquePayloadBytesReceived"); ok {
		t.Fatal("unagreed field appeared in the catalogue")
	}
	if len(metrics.FieldsForKind("unknown")) != 0 {
		t.Fatal("unknown endpoint kind had fields")
	}
	field, _ := metrics.FieldInfo("txBytes")
	field.Kinds[0] = "changed"
	fields := metrics.FieldsForKind(metrics.KindBackend)
	fields[0].Kinds[0] = "changed"
	fresh, _ := metrics.FieldInfo("txBytes")
	if fresh.Kinds[0] != metrics.KindLoadBalancer {
		t.Fatal("mutating catalogue metadata changed the shared catalogue")
	}
}
