package links

import (
	"math/bits"
	"time"
)

// WFQ labels use 128 integer bits and 64 fractional bits, in byte rounds.
// Words are [integer-high, integer-low, fraction].
// The integer part fits sequence64 packet admissions times any valid int64 size.
type wfqTag [3]uint64

func wfqBytes(size int) wfqTag { return wfqTag{0, uint64(size), 0} }

func wfqService(elapsed time.Duration, bitsPerSecond int64) wfqTag {
	high, low := bits.Mul64(uint64(elapsed), uint64(bitsPerSecond))
	return (wfqTag{high, low, 0}).divide(8 * uint64(time.Second))
}

func (tag wfqTag) less(other wfqTag) bool {
	for index := range tag {
		if tag[index] != other[index] {
			return tag[index] < other[index]
		}
	}
	return false
}

func (tag wfqTag) add(other wfqTag) wfqTag {
	var result wfqTag
	var carry uint64
	for index := len(tag) - 1; index >= 0; index-- {
		result[index], carry = bits.Add64(tag[index], other[index], carry)
	}
	if carry != 0 {
		panic("network: WFQ virtual label overflow")
	}
	return result
}

func (tag wfqTag) subtract(other wfqTag) wfqTag {
	var result wfqTag
	var borrow uint64
	for index := len(tag) - 1; index >= 0; index-- {
		result[index], borrow = bits.Sub64(tag[index], other[index], borrow)
	}
	if borrow != 0 {
		panic("network: WFQ virtual label underflow")
	}
	return result
}

func (tag wfqTag) multiply(multiplier uint64) wfqTag {
	var result wfqTag
	var carry uint64
	for index := len(tag) - 1; index >= 0; index-- {
		high, low := bits.Mul64(tag[index], multiplier)
		var overflow uint64
		result[index], overflow = bits.Add64(low, carry, 0)
		carry = high + overflow
	}
	if carry != 0 {
		panic("network: WFQ virtual label overflow")
	}
	return result
}

func (tag wfqTag) divide(divisor uint64) wfqTag {
	var result wfqTag
	var remainder uint64
	for index := range tag {
		result[index], remainder = bits.Div64(remainder, tag[index], divisor)
	}
	return result
}
