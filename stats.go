//go:build linux

package cgroupv2

type Stats struct {
	MemoryCurrent string
	MemoryPeak    string
	PidsCurrent   string
	CPUStat       string
	IOStat        string
	CGroupEvents  string
}

func (c *CGroup) Stats() (*Stats, error) {
	stats := &Stats{}

	stats.MemoryCurrent, _ = c.read("memory.current")
	stats.MemoryPeak, _ = c.read("memory.peak")
	stats.PidsCurrent, _ = c.read("pids.current")
	stats.CPUStat, _ = c.read("cpu.stat")
	stats.IOStat, _ = c.read("io.stat")
	stats.CGroupEvents, _ = c.read("cgroup.events")

	return stats, nil
}
