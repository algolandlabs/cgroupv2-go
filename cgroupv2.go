//go:build linux

package cgroupv2

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const DefaultBasePath = "/sys/fs/cgroup"

type CGroup struct {
	Name string
	Path string

	Memory MemoryConfig
	CPU    CPUConfig
	Pids   PidsConfig
	IO     IOConfig
	Cpuset CpusetConfig
}

func New(name string) *CGroup {
	return &CGroup{
		Name: name,
		Path: filepath.Join(DefaultBasePath, name),
	}
}

func NewAt(basePath, name string) *CGroup {
	return &CGroup{
		Name: name,
		Path: filepath.Join(basePath, name),
	}
}

func (c *CGroup) Create() error {
	return os.MkdirAll(c.Path, 0755)
}

func (c *CGroup) Apply(pid int) error {
	if pid <= 0 {
		return ErrInvalidPID
	}

	if err := c.Create(); err != nil {
		return fmt.Errorf("create cgroup: %w", err)
	}

	if err := c.Memory.Apply(c); err != nil {
		return fmt.Errorf("apply memory: %w", err)
	}

	if err := c.CPU.Apply(c); err != nil {
		return fmt.Errorf("apply cpu: %w", err)
	}

	if err := c.Pids.Apply(c); err != nil {
		return fmt.Errorf("apply pids: %w", err)
	}

	if err := c.IO.Apply(c); err != nil {
		return fmt.Errorf("apply io: %w", err)
	}

	if err := c.Cpuset.Apply(c); err != nil {
		return fmt.Errorf("apply cpuset: %w", err)
	}

	if err := c.write("cgroup.procs", strconv.Itoa(pid)); err != nil {
		return fmt.Errorf("attach pid: %w", err)
	}

	return nil
}

func (c *CGroup) AddPID(pid int) error {
	if pid <= 0 {
		return ErrInvalidPID
	}

	return c.write("cgroup.procs", strconv.Itoa(pid))
}

func (c *CGroup) Freeze() error {
	return c.write("cgroup.freeze", "1")
}

func (c *CGroup) Unfreeze() error {
	return c.write("cgroup.freeze", "0")
}

func (c *CGroup) Kill() error {
	return c.write("cgroup.kill", "1")
}

func (c *CGroup) Remove() error {
	return os.Remove(c.Path)
}

func (c *CGroup) RemoveAll() error {
	return os.RemoveAll(c.Path)
}

func (c *CGroup) write(file string, value string) error {
	if value == "" {
		return nil
	}

	return os.WriteFile(filepath.Join(c.Path, file), []byte(value), 0644)
}

func (c *CGroup) read(file string) (string, error) {
	data, err := os.ReadFile(filepath.Join(c.Path, file))
	if err != nil {
		return "", err
	}

	return string(data), nil
}
