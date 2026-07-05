//go:build linux

package cgroupv2

import (
	"os"
	"path/filepath"
)

func EnableControllers(basePath string, controllers ...string) error {
	for _, controller := range controllers {
		value := "+" + controller

		if err := os.WriteFile(
			filepath.Join(basePath, "cgroup.subtree_control"),
			[]byte(value),
			0644,
		); err != nil {
			return err
		}
	}

	return nil
}
