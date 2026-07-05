//go:build linux

package cgroupv2

type PidsConfig struct {
	Max string
}

func (p PidsConfig) Apply(c *CGroup) error {
	return c.write("pids.max", p.Max)
}
