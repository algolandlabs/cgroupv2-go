//go:build linux

package cgroupv2_test

import (
	"os"
	"testing"

	cgroup "github.com/algolandlabs/cgroupv2-go"
)

func TestCGroupV2Apply(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("cgroup test requires root")
	}

	basePath := "/sys/fs/cgroup"

	_ = cgroup.EnableControllers(basePath, "pids", "memory", "cpu")

	cg := cgroup.New("test-cgroupv2")

	cg.Memory.Max = cgroup.Bytes(64 * 1024 * 1024)
	cg.Memory.SwapMax = "0"
	cg.Pids.Max = "50"
	cg.CPU.Max = cgroup.CPUQuota(50)
	cg.CPU.Weight = 100

	if err := cg.Apply(os.Getpid()); err != nil {
		t.Fatalf("apply cgroup failed: %v", err)
	}

	defer cg.RemoveAll()

	stats, err := cg.Stats()
	t.Log(stats)
	if err != nil {
		t.Fatalf("stats failed: %v", err)
	}

	if stats.MemoryCurrent == "" {
		t.Fatal("memory.current is empty")
	}

	if stats.PidsCurrent == "" {
		t.Fatal("pids.current is empty")
	}
}
