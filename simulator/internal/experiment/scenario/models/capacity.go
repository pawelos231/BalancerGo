package models

type CapacityLimit struct {
	SegmentsPerSecond float64 `json:"segmentsPerSecond"`
	Unlimited         bool    `json:"unlimited"`
}

type ProfileMean struct {
	Mean          float64 `json:"mean"`
	AbsoluteError float64 `json:"absoluteError"`
	Method        string  `json:"method"`
}

// CapacityExplanation records the nominal inputs and limits used for one state.
type CapacityExplanation struct {
	ReferenceMSSBytes int           `json:"referenceMSSBytes"`
	SegmentsPerACK    int           `json:"segmentsPerACK"`
	CPU               CapacityLimit `json:"cpu"`
	Data              CapacityLimit `json:"data"`
	ACK               CapacityLimit `json:"ack"`
	Capacity          CapacityLimit `json:"capacity"`

	MeanCPUCostNanoseconds  ProfileMean `json:"meanCPUCostNanoseconds"`
	MeanFromLBBitsPerSecond ProfileMean `json:"meanFromLBBitsPerSecond"`
	MeanToLBBitsPerSecond   ProfileMean `json:"meanToLBBitsPerSecond"`
}

// CloneCapacity detaches the optional explanation; all nested fields are values.
func CloneCapacity(value *CapacityExplanation) *CapacityExplanation {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
