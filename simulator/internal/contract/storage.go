package contract

// StorageStatus describes PostgreSQL availability separately from HTTP liveness.
// Ready means the connection and migrations passed the latest background check.
type StorageStatus struct {
	Status        string `json:"status"`
	SchemaVersion int    `json:"schemaVersion"`
	Message       string `json:"message,omitempty"`
}
