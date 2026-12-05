package tcp

import "math"

const (
	MaxWindowScale        = 14
	MaxReceiveBufferBytes = math.MaxUint16 << MaxWindowScale
)

// ReceiveWindowScale chooses the smallest shift that can represent the buffer.
// For example, 128 KiB needs shift 2: 32768 on the wire represents 131072 bytes.
func ReceiveWindowScale(capacity uint32) uint8 {
	var shift uint8
	for capacity > math.MaxUint16<<shift && shift < MaxWindowScale {
		shift++
	}
	return shift
}

// EncodeReceiveWindow keeps SYN windows unscaled when called with shift zero.
// Rounding down never advertises more space than the receiver can accept.
func EncodeReceiveWindow(bytes uint64, shift uint8) uint16 {
	return uint16(min(bytes>>min(shift, MaxWindowScale), math.MaxUint16))
}

// DecodeReceiveWindow applies the peer's fixed shift after the SYN exchange.
// RFC 7323 requires received exponents above 14 to be interpreted as 14.
func DecodeReceiveWindow(bytes uint16, shift uint8) uint64 {
	return uint64(bytes) << min(shift, MaxWindowScale)
}
