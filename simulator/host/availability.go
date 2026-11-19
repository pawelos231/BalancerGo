package host

// SetAvailableCores limits new service starts; packets already running finish normally.
// Setting zero pauses the FIFO, and restoring capacity schedules its ordinary pump.
func (h *Host) SetAvailableCores(cores int, enabled bool) {
	if cores < 0 || cores > h.config.Cores {
		panic("host: available cores must be between zero and configured cores")
	}
	if h.stopped {
		return
	}
	h.accountBusyTime()
	h.availableCores = cores
	h.availabilityEnabled = enabled
	PreparedConfig{host: h}.Resume()
}
