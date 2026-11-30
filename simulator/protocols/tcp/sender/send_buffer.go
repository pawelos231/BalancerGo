package sender

// pendingSegment keeps the original ACK while confirmed payload trims Seq and Size.
type pendingSegment struct {
	Seq  uint64
	Ack  uint64
	Size int
}

// sendBuffer keeps sent segments in sequence order until their ACK arrives.
// For example, [1,1025) stays here while the backend still reports ACK=1.
type sendBuffer struct {
	segments          []pendingSegment
	firstPendingIndex int
}

// hasPending reports whether any sent payload still needs an ACK.
func (buffer *sendBuffer) hasPending() bool {
	return buffer.firstPendingIndex < len(buffer.segments)
}

// oldest is the first fragment to retry; callers first check hasPending.
func (buffer *sendBuffer) oldest() pendingSegment {
	return buffer.segments[buffer.firstPendingIndex]
}

// append records a newly sent segment after all earlier unconfirmed segments.
func (buffer *sendBuffer) append(segment pendingSegment) {
	buffer.segments = append(buffer.segments, segment)
}

// acknowledge removes confirmed segments and trims the first remaining fragment.
// Example: [1,1025), [1025,2049) with ACK=1500 leaves only [1500,2049).
func (buffer *sendBuffer) acknowledge(ack uint64) {
	for buffer.hasPending() {
		segment := &buffer.segments[buffer.firstPendingIndex]
		// Stop if ACK has not advanced past the start of the first pending segment.
		if ack <= segment.Seq {
			break
		}

		segmentEnd := segment.Seq + uint64(segment.Size)
		if ack < segmentEnd {
			// The ACK ends inside this segment; retain only its missing suffix.
			segment.Size = int(segmentEnd - ack)
			segment.Seq = ack
			break
		}

		buffer.segments[buffer.firstPendingIndex] = pendingSegment{}
		buffer.firstPendingIndex++
	}

	remainingSegments := len(buffer.segments) - buffer.firstPendingIndex
	if remainingSegments == 0 {
		buffer.segments = buffer.segments[:0]
		buffer.firstPendingIndex = 0
		return
	}

	// Compact when there are at least as many acknowledged slots as pending segments.
	// Example: ACK confirms 3 of 5 segments: firstPendingIndex=3, remainingSegments=2.
	// [empty, empty, empty, A, B] becomes [A, B], with firstPendingIndex reset to 0.
	if buffer.firstPendingIndex >= remainingSegments {
		copy(buffer.segments, buffer.segments[buffer.firstPendingIndex:])
		clear(buffer.segments[remainingSegments:])
		buffer.segments = buffer.segments[:remainingSegments]
		buffer.firstPendingIndex = 0
	}
}

// reset releases pending records when the connection closes or is interrupted.
func (buffer *sendBuffer) reset() {
	buffer.segments = nil
	buffer.firstPendingIndex = 0
}
