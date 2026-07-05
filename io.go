//go:build linux

package cgroupv2

type IOConfig struct {
	Max    string
	Weight string
}

func (io IOConfig) Apply(c *CGroup) error {
	if err := c.write("io.max", io.Max); err != nil {
		return err
	}

	if err := c.write("io.weight", io.Weight); err != nil {
		return err
	}

	return nil
}
