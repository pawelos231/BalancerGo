package metrics

const (
	ValueUint64     = "uint64"
	ValueInt64      = "int64"
	ValuePercentage = "percentage"
	ValueFloat64    = "float64"
)

// Field describes a source value, rather than a rate derived from that value.
// Kinds lists the endpoint types that can supply it. Integer values and weights
// are encoded as decimal strings in Sample.Values.
type Field struct {
	Name        string   `json:"name"`
	Unit        string   `json:"unit"`
	Kinds       []string `json:"kinds"`
	ValueType   string   `json:"valueType"`
	Cumulative  bool     `json:"cumulative"`
	Description string   `json:"description"`
}

var catalog = []Field{
	{
		Name:       "txBytes",
		Unit:       "bytes",
		Kinds:      allKinds(),
		ValueType:  ValueUint64,
		Cumulative: true,
		Description: "Cumulative bytes transmitted through the endpoint's assigned network resources, " +
			"including packet overhead and retransmissions.",
	},
	{
		Name:       "rxBytes",
		Unit:       "bytes",
		Kinds:      allKinds(),
		ValueType:  ValueUint64,
		Cumulative: true,
		Description: "Cumulative bytes received through the endpoint's assigned network resources, " +
			"including packet overhead and retransmissions.",
	},
	{
		Name:        "droppedPacketsCPU",
		Unit:        "packets",
		Kinds:       hostKinds(),
		ValueType:   ValueUint64,
		Cumulative:  true,
		Description: "Rejected packet-processing jobs; excludes reporting, control and other non-packet CPU jobs.",
	},
	{
		Name:       "droppedPacketsNetwork",
		Unit:       "packets",
		Kinds:      allKinds(),
		ValueType:  ValueUint64,
		Cumulative: true,
		Description: "Rejected packet admission attempts at the endpoint's assigned network resources, " +
			"counted once per resource attempt.",
	},
	{
		Name:       "offeredPacketsCPU",
		Unit:       "packets",
		Kinds:      hostKinds(),
		ValueType:  ValueUint64,
		Cumulative: true,
		Description: "All attempts to admit packet-processing jobs to the same CPU resource, " +
			"including rejected attempts.",
	},
	{
		Name:       "offeredPacketsNetwork",
		Unit:       "packets",
		Kinds:      allKinds(),
		ValueType:  ValueUint64,
		Cumulative: true,
		Description: "All packet admission attempts at the same network resources as droppedPacketsNetwork, " +
			"including control traffic and rejected attempts.",
	},
	{
		Name:        "cpuUtilization",
		Unit:        "percent",
		Kinds:       hostKinds(),
		ValueType:   ValuePercentage,
		Description: "Modeled CPU utilization, rounded to a whole percentage from 0 through 100 for the archive.",
	},
	{
		Name:      "queuePackets",
		Unit:      "packets",
		Kinds:     allKinds(),
		ValueType: ValueUint64,
		Description: "Current packets waiting in the endpoint's assigned network queues; " +
			"excludes CPU jobs and packets already transmitting.",
	},
	{
		Name:        "activeClients",
		Unit:        "clients",
		Kinds:       []string{KindLoadBalancer},
		ValueType:   ValueUint64,
		Description: "Current active clients in the simulation, including clients still completing teardown.",
	},
	{
		Name:        "receivedDataPackets",
		Unit:        "packets",
		Kinds:       []string{KindBackend},
		ValueType:   ValueUint64,
		Cumulative:  true,
		Description: "Received data packets, including retransmitted data packets.",
	},
	{
		Name:       "dataACKPacketsSent",
		Unit:       "packets",
		Kinds:      []string{KindBackend},
		ValueType:  ValueUint64,
		Cumulative: true,
		Description: "Sent data ACK packets; delayed ACK and retransmission behavior can make this " +
			"differ from receivedDataPackets.",
	},
	{
		Name:       "confirmedPayloadBytes",
		Unit:       "bytes",
		Kinds:      []string{KindClient},
		ValueType:  ValueUint64,
		Cumulative: true,
		Description: "Unique payload bytes cumulatively acknowledged to the client; " +
			"excludes packet overhead and repeated acknowledgments.",
	},
	{
		Name:        "cwndBytes",
		Unit:        "bytes",
		Kinds:       []string{KindClient},
		ValueType:   ValueUint64,
		Description: "Current congestion-control window in bytes.",
	},
	{
		Name:       "cpuQueueWaitNanoseconds",
		Unit:       "nanoseconds",
		Kinds:      hostKinds(),
		ValueType:  ValueUint64,
		Cumulative: true,
		Description: "Sum of virtual FIFO waiting time across packet-processing jobs, including unfinished waits; " +
			"excludes processing and non-packet jobs.",
	},
	{
		Name:       "networkQueueWaitNanoseconds",
		Unit:       "nanoseconds",
		Kinds:      allKinds(),
		ValueType:  ValueUint64,
		Cumulative: true,
		Description: "Sum of virtual waiting time across packets in assigned network queues, " +
			"including unfinished waits; excludes transmission and travel.",
	},
	{
		Name:       "egressBandwidthBlockedNanoseconds",
		Unit:       "nanoseconds",
		Kinds:      []string{KindLoadBalancer},
		ValueType:  ValueInt64,
		Cumulative: true,
		Description: "Virtual time ready LB output waits for the shared egress bandwidth budget; " +
			"counted once for the resource.",
	},
	{
		Name:       "cwndBlockedNanoseconds",
		Unit:       "nanoseconds",
		Kinds:      []string{KindClient},
		ValueType:  ValueInt64,
		Cumulative: true,
		Description: "Virtual time new payload is ready after handshake but congestion-control " +
			"flight-space rules prevent sending.",
	},
	{
		Name:       "rwndBlockedNanoseconds",
		Unit:       "nanoseconds",
		Kinds:      []string{KindClient},
		ValueType:  ValueInt64,
		Cumulative: true,
		Description: "Virtual time new payload is ready after handshake but the peer receive-window " +
			"boundary prevents sending.",
	},
	{
		Name:       "workloadGapWaitNanoseconds",
		Unit:       "nanoseconds",
		Kinds:      []string{KindClient},
		ValueType:  ValueInt64,
		Cumulative: true,
		Description: "Virtual time remaining new payload waits for its workload release time; " +
			"excludes congestion-control pacing and final ACK waits.",
	},
	{
		Name:       "dataACKPendingNanoseconds",
		Unit:       "nanoseconds",
		Kinds:      []string{KindClient},
		ValueType:  ValueInt64,
		Cumulative: true,
		Description: "Virtual time any sent payload awaits cumulative ACK, " +
			"including ordinary RTT without loss.",
	},
	{
		Name:        "baseWeight",
		Unit:        "weight",
		Kinds:       []string{KindBackend},
		ValueType:   ValueFloat64,
		Description: "Backend base routing weight read from the load balancer's backend state.",
	},
	{
		Name:        "proposedWeight",
		Unit:        "weight",
		Kinds:       []string{KindBackend},
		ValueType:   ValueFloat64,
		Description: "Backend routing weight proposed by the controller, read from load-balancer state.",
	},
	{
		Name:        "appliedWeight",
		Unit:        "weight",
		Kinds:       []string{KindBackend},
		ValueType:   ValueFloat64,
		Description: "Backend routing weight actually applied to new connections by the load balancer.",
	},
}

// FieldsForKind returns the stable catalogue order and detached metadata.
// An unknown endpoint kind has no available fields.
func FieldsForKind(kind string) []Field {
	fields := make([]Field, 0)
	for _, field := range catalog {
		if supportsKind(field, kind) {
			fields = append(fields, copyField(field))
		}
	}
	return fields
}

func FieldInfo(name string) (Field, bool) {
	for _, field := range catalog {
		if field.Name == name {
			return copyField(field), true
		}
	}
	return Field{}, false
}

func supportsKind(field Field, kind string) bool {
	for _, available := range field.Kinds {
		if available == kind {
			return true
		}
	}
	return false
}

func copyField(field Field) Field {
	field.Kinds = append([]string(nil), field.Kinds...)
	return field
}

func allKinds() []string {
	return []string{KindLoadBalancer, KindBackend, KindClient}
}

func hostKinds() []string {
	return []string{KindLoadBalancer, KindBackend}
}
