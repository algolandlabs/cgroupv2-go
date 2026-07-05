//go:build linux

package cgroupv2

type CpusetConfig struct {
	CPUs string
	Mems string
}

func (cp CpusetConfig) Apply(c *CGroup) error {
	if err := c.write("cpuset.cpus", cp.CPUs); err != nil {
		return err
	}

	if err := c.write("cpuset.mems", cp.Mems); err != nil {
		return err
	}

	return nil
}
