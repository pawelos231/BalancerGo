package algorithms

import (
	"errors"
	"math"
)

// Weight is a relative routing weight in [0,1]; weights need not sum to one.
// Its zero value means the default 1. NewWeight(0) explicitly disables new mappings.
type Weight struct {
	value    float64
	explicit bool
}

// NewWeight records an explicit value, including zero and one.
func NewWeight(value float64) (Weight, error) {
	finite := !math.IsNaN(value) && !math.IsInf(value, 0)
	withinRange := value >= 0 && value <= 1
	if !finite || !withinRange {
		return Weight{}, errors.New("routing weight must be finite and between 0 and 1")
	}

	return Weight{value: value, explicit: true}, nil
}

// Value resolves an omitted weight to 1; an explicit zero stays zero.
func (weight Weight) Value() float64 {
	if !weight.explicit {
		return 1
	}
	return weight.value
}

// IsExplicit distinguishes a declared 1 from the identical default value.
func (weight Weight) IsExplicit() bool { return weight.explicit }
