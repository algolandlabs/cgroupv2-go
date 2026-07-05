# cgroupv2-go

A lightweight Go package for managing **Linux cgroup v2**.

It provides a simple API for creating cgroups, applying resource limits, attaching processes, reading statistics, freezing, killing, and removing cgroups.

> **Linux only**

---

## Features

- Create cgroup v2
- Memory limits
- CPU limits
- PID limits
- IO limits
- CPUSet support
- Freeze / Unfreeze
- Kill all processes
- Read cgroup statistics
- Remove cgroups
- Simple Go API

---

## Installation

```bash
go get github.com/algolandlabs/cgroupv2-go
```

---

## Example

```go
package main

import (
	"log"
	"os"

	cgroup "github.com/algolandlabs/cgroupv2-go"
)

func main() {
	cg := cgroup.New("judge")

	cg.Memory.Max = cgroup.Bytes(128 * 1024 * 1024)
	cg.Memory.SwapMax = "0"

	cg.Pids.Max = "32"

	cg.CPU.Max = cgroup.CPUQuota(50)
	cg.CPU.Weight = 100

	if err := cg.Apply(os.Getpid()); err != nil {
		log.Fatal(err)
	}

	defer cg.RemoveAll()
}
```

---

## Memory

```go
cg.Memory.Max = cgroup.Bytes(512 * 1024 * 1024)

cg.Memory.High = cgroup.Bytes(256 * 1024 * 1024)

cg.Memory.Low = cgroup.Bytes(128 * 1024 * 1024)

cg.Memory.Min = cgroup.Bytes(64 * 1024 * 1024)

cg.Memory.SwapMax = "0"
```

---

## CPU

```go
cg.CPU.Max = cgroup.CPUQuota(50)

cg.CPU.Weight = 100
```

or

```go
cg.CPU.Max = cgroup.CPUQuotaRaw(50000, 100000)
```

---

## PID Limit

```go
cg.Pids.Max = "20"
```

or

```go
cg.Pids.Max = cgroup.Max()
```

---

## IO

```go
cg.IO.Max = cgroup.IOMax(
	8,
	0,
	"10M",
	"10M",
	"1000",
	"1000",
)
```

---

## CPUSet

```go
cg.Cpuset.CPUs = "0-1"

cg.Cpuset.Mems = "0"
```

---

## Freeze

```go
err := cg.Freeze()
```

Resume execution

```go
err := cg.Unfreeze()
```

---

## Kill

Kill every process inside the cgroup.

```go
err := cg.Kill()
```

---

## Add another process

```go
err := cg.AddPID(pid)
```

---

## Statistics

```go
stats, err := cg.Stats()

fmt.Println(stats.MemoryCurrent)
fmt.Println(stats.PidsCurrent)
fmt.Println(stats.CPUStat)
```

---

## Enable Controllers

Before creating child cgroups, enable the required controllers on the parent cgroup.

```go
err := cgroup.EnableControllers(
	"/sys/fs/cgroup",
	"memory",
	"cpu",
	"pids",
	"io",
)
```

---

## Remove

```go
defer cg.RemoveAll()
```

---

## Requirements

- Linux Kernel 5+
- cgroup v2
- Root privileges
- Go 1.22+

---

## Docker

```bash
docker run \
    --rm \
    --privileged \
    --cgroupns=host \
    your-image
```
