package model

// SYNCookieMode selects stateless handshake challenges only when the SYN backlog is full.
type SYNCookieMode string

const (
	SYNCookiesOff        SYNCookieMode = "off"
	SYNCookiesOnOverflow SYNCookieMode = "on-overflow"
)

func (mode SYNCookieMode) Valid() bool {
	return mode == SYNCookiesOff || mode == SYNCookiesOnOverflow
}

// SYNCookieStats separates challenge/recovery events from invalid cookie reply drops.
type SYNCookieStats struct {
	ChallengesSent           uint64
	AcceptedConnections      uint64
	ValidationDroppedPackets uint64
}
