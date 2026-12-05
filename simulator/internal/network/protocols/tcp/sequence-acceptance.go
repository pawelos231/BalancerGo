package tcp

// AcceptableACKSequence checks a zero-length segment against the receive window.
// With RCV.NXT=1 and RCV.WND=8, ACK sequences 1 through 8 are acceptable.
// A closed window accepts only RCV.NXT. Subtraction avoids a wrapping right edge.
func AcceptableACKSequence(sequence, next, window uint64) bool {
	if window == 0 {
		return sequence == next
	}
	return sequence >= next && sequence-next < window
}
