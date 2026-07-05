//go:build linux

package cgroupv2

type MemoryConfig struct {
	Min     string
	Low     string
	High    string
	Max     string
	SwapMax string
}

func (m MemoryConfig) Apply(c *CGroup) error {
	if err := c.write("memory.min", m.Min); err != nil {
		return err
	}
	if err := c.write("memory.low", m.Low); err != nil {
		return err
	}
	if err := c.write("memory.high", m.High); err != nil {
		return err
	}
	if err := c.write("memory.max", m.Max); err != nil {
		return err
	}
	if err := c.write("memory.swap.max", m.SwapMax); err != nil {
		return err
	}

	return nil
}
