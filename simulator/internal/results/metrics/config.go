package metrics

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
	"time"
)

const (
	CurrentConfigVersion        = 1
	DefaultMaxHistorySamples    = 100_000
	DefaultMaxHistoryPayloadMiB = 64
	MaxHistorySamples           = 9_007_199_254_740_991
	MaxHistoryPayloadMiB        = math.MaxInt64 / (1 << 20)
)

// DefaultConfig returns independent slices and sections on every call. The
// default records aggregate LB and backend history without per-client history.
func DefaultConfig() Config {
	return Config{
		Limits: Limits{
			MaxHistorySamples:    DefaultMaxHistorySamples,
			MaxHistoryPayloadMiB: DefaultMaxHistoryPayloadMiB,
		},
		MetricsConfigVersion: CurrentConfigVersion,
		History: History{
			LoadBalancer: &Section{
				EveryVirtualSeconds: 1,
				Fields: []string{
					"txBytes", "rxBytes", "droppedPacketsCPU", "offeredPacketsCPU",
					"droppedPacketsNetwork", "offeredPacketsNetwork", "cpuUtilization", "queuePackets",
					"activeClients",
				},
			},
			Backends: &Section{
				EveryVirtualSeconds: 5,
				Fields: []string{
					"txBytes", "rxBytes", "droppedPacketsCPU", "offeredPacketsCPU",
					"droppedPacketsNetwork", "offeredPacketsNetwork", "cpuUtilization", "queuePackets",
					"receivedDataPackets", "dataACKPacketsSent",
				},
			},
		},
	}
}

// Decode accepts one JSON document and rejects unknown properties, malformed
// types and invalid configurations. It does not fill omitted limits or fields.
func Decode(data []byte) (Config, error) {
	if err := validateDocumentShape(data); err != nil {
		return Config{}, err
	}
	var config Config
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("metrics: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return Config{}, fmt.Errorf("metrics: expected exactly one JSON object")
	}
	if err := Validate(config); err != nil {
		return Config{}, err
	}
	return config, nil
}

// UnmarshalJSON keeps the JSON selection union explicit. Empty inactive modes
// still count as declared modes, rather than being silently treated as absent.
func (selection *Selection) UnmarshalJSON(data []byte) error {
	var properties map[string]json.RawMessage
	if err := json.Unmarshal(data, &properties); err != nil {
		return err
	}
	if len(properties) != 1 {
		return fmt.Errorf("metrics select: declare exactly one of all, ids or groups")
	}
	var decoded Selection
	for name, value := range properties {
		var err error
		switch name {
		case "all":
			err = json.Unmarshal(value, &decoded.All)
		case "ids":
			err = json.Unmarshal(value, &decoded.IDs)
		case "groups":
			err = json.Unmarshal(value, &decoded.Groups)
		default:
			return fmt.Errorf("metrics select: unknown field %q", name)
		}
		if err != nil {
			return fmt.Errorf("metrics select.%s: %w", name, err)
		}
	}
	*selection = decoded
	return nil
}

func Validate(config Config) error {
	if config.MetricsConfigVersion != CurrentConfigVersion {
		return fmt.Errorf("metrics.metricsConfigVersion: expected version %d", CurrentConfigVersion)
	}
	if config.Limits.MaxHistorySamples == 0 || config.Limits.MaxHistorySamples > MaxHistorySamples {
		return fmt.Errorf("metrics.limits.maxHistorySamples: expected an integer from 1 through %d", MaxHistorySamples)
	}
	if config.Limits.MaxHistoryPayloadMiB == 0 || config.Limits.MaxHistoryPayloadMiB > MaxHistoryPayloadMiB {
		return fmt.Errorf("metrics.limits.maxHistoryPayloadMiB: expected an integer from 1 through %d", MaxHistoryPayloadMiB)
	}
	for _, entry := range config.sections() {
		if entry.section == nil {
			continue
		}
		if err := validateSection(entry.path, entry.kind, *entry.section); err != nil {
			return err
		}
	}
	return nil
}

func validateSection(path, kind string, section Section) error {
	if _, err := intervalDuration(section.EveryVirtualSeconds); err != nil {
		return fmt.Errorf("%s.everyVirtualSeconds: %w", path, err)
	}
	if len(section.Fields) == 0 {
		return fmt.Errorf("%s.fields: select at least one field", path)
	}
	seen := make(map[string]bool, len(section.Fields))
	for index, name := range section.Fields {
		field, exists := FieldInfo(name)
		if !exists {
			return fmt.Errorf("%s.fields[%d]: unknown field %q", path, index, name)
		}
		if !supportsKind(field, kind) {
			return fmt.Errorf("%s.fields[%d]: field %q is unavailable for %s", path, index, name, kind)
		}
		if seen[name] {
			return fmt.Errorf("%s.fields[%d]: duplicate field %q", path, index, name)
		}
		seen[name] = true
	}
	if section.Select == nil {
		return nil
	}
	if kind == KindLoadBalancer {
		return fmt.Errorf("%s.select: the singleton load balancer does not accept a selection", path)
	}
	return validateSelection(path+".select", kind, *section.Select)
}

func validateSelection(path, kind string, selection Selection) error {
	modes := 0
	if selection.All {
		modes++
	}
	if len(selection.IDs) != 0 {
		modes++
	}
	if len(selection.Groups) != 0 {
		modes++
	}
	if modes != 1 {
		return fmt.Errorf("%s: choose exactly one of all=true, nonempty ids, or nonempty groups", path)
	}
	if len(selection.Groups) != 0 && kind != KindClient {
		return fmt.Errorf("%s.groups: groups are available only for clients", path)
	}
	if err := validateIdentifiers(path+".ids", selection.IDs); err != nil {
		return err
	}
	return validateIdentifiers(path+".groups", selection.Groups)
}

func validateIdentifiers(path string, values []string) error {
	seen := make(map[string]bool, len(values))
	for index, value := range values {
		if strings.TrimSpace(value) == "" || strings.TrimSpace(value) != value {
			return fmt.Errorf("%s[%d]: expected a nonempty identifier without surrounding whitespace", path, index)
		}
		if seen[value] {
			return fmt.Errorf("%s[%d]: duplicate identifier %q", path, index, value)
		}
		seen[value] = true
	}
	return nil
}

func intervalDuration(seconds float64) (time.Duration, error) {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 1e-9 {
		return 0, fmt.Errorf("expected a finite positive interval of at least one nanosecond")
	}
	nanoseconds := math.Round(seconds * float64(time.Second))
	if nanoseconds >= float64(math.MaxInt64) {
		return 0, fmt.Errorf("interval exceeds the int64 virtual-nanosecond range")
	}
	return time.Duration(nanoseconds), nil
}

type sectionEntry struct {
	path    string
	kind    string
	section *Section
}

func (config Config) sections() []sectionEntry {
	return []sectionEntry{
		{"metrics.history.loadBalancer", KindLoadBalancer, config.History.LoadBalancer},
		{"metrics.history.backends", KindBackend, config.History.Backends},
		{"metrics.history.clients", KindClient, config.History.Clients},
	}
}
