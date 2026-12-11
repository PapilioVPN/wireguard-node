package stats

import (
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"time"
)

// Runtime contains process-scoped Go counters and an execution-scoped uptime.
type Runtime struct {
	Goroutines      uint64 `json:"goroutines"`
	GCCycles        uint64 `json:"gc_cycles"`
	AllocBytes      uint64 `json:"alloc_bytes"`
	TotalAllocBytes uint64 `json:"total_alloc_bytes"`
	SysBytes        uint64 `json:"sys_bytes"`
	Mallocs         uint64 `json:"mallocs"`
	Frees           uint64 `json:"frees"`
	LiveObjects     uint64 `json:"live_objects"`
	PauseTotalNS    uint64 `json:"pause_total_ns"`
	UptimeSeconds   uint64 `json:"uptime_seconds"`
}

// RuntimeSampler reuses the standard library's GC history scratch space.
// Calls are serialized by the owner of the WireGuard execution.
type RuntimeSampler struct {
	gc debug.GCStats
}

func (s *RuntimeSampler) Read(startedAt time.Time) Runtime {
	samples := [...]metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/gc/heap/allocs:bytes"},
		{Name: "/memory/classes/total:bytes"},
		{Name: "/gc/heap/allocs:objects"},
		{Name: "/gc/heap/frees:objects"},
		{Name: "/gc/heap/tiny/allocs:objects"},
	}
	metrics.Read(samples[:])
	debug.ReadGCStats(&s.gc)
	allocs, frees, tiny := samples[3].Value.Uint64(), samples[4].Value.Uint64(), samples[5].Value.Uint64()
	return Runtime{
		Goroutines: uint64(runtime.NumGoroutine()), GCCycles: uint64(s.gc.NumGC),
		AllocBytes: samples[0].Value.Uint64(), TotalAllocBytes: samples[1].Value.Uint64(), SysBytes: samples[2].Value.Uint64(),
		// MemStats includes each tiny co-allocation in both counts.
		Mallocs: allocs + tiny, Frees: frees + tiny, LiveObjects: allocs - frees,
		PauseTotalNS: uint64(s.gc.PauseTotal), UptimeSeconds: uint64(time.Since(startedAt) / time.Second),
	}
}
