//go:build linux

package cgroupv2

import "strconv"

type CPUConfig struct {
	Max        string
	Weight     int
	WeightNice int
}

func (cpu CPUConfig) Apply(c *CGroup) error {
	if err := c.write("cpu.max", cpu.Max); err != nil {
		return err
	}

	if cpu.Weight > 0 {
		if err := c.write("cpu.weight", strconv.Itoa(cpu.Weight)); err != nil {
			return err
		}
	}

	if cpu.WeightNice != 0 {
		if err := c.write("cpu.weight.nice", strconv.Itoa(cpu.WeightNice)); err != nil {
			return err
		}
	}

	return nil
}
