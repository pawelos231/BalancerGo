package models

// ClientSourceMode selects ordinary TCP traffic or one-shot SYN creation.
type ClientSourceMode string

const (
	SourceTCP     ClientSourceMode = "tcp"
	SourceSYNOnly ClientSourceMode = "syn-only"
)
