// Package stats measures one managed WireGuard execution at a time.
package stats

type Traffic struct {
	UplinkBytes   uint64 `json:"uplink_bytes"`
	DownlinkBytes uint64 `json:"downlink_bytes"`
}

// InterfaceWindow tracks a read/reset baseline. The execution owner
// serializes reads and discards the window with the native generation.
type InterfaceWindow struct {
	base Traffic
	set  bool
}

func (w *InterfaceWindow) Read(current Traffic, reset bool) Traffic {
	if !w.set || current.UplinkBytes < w.base.UplinkBytes || current.DownlinkBytes < w.base.DownlinkBytes {
		w.base = current
		w.set = true
		return Traffic{}
	}
	out := Traffic{
		UplinkBytes:   current.UplinkBytes - w.base.UplinkBytes,
		DownlinkBytes: current.DownlinkBytes - w.base.DownlinkBytes,
	}
	if reset {
		w.base = current
	}
	return out
}
