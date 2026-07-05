//go:build linux

package cgroupv2

import (
	"fmt"
	"strconv"
)

func Bytes(n int64) string {
	return strconv.FormatInt(n, 10)
}

func Max() string {
	return "max"
}

func CPUQuota(percent int) string {
	period := 100000
	quota := percent * 1000

	return fmt.Sprintf("%d %d", quota, period)
}

func CPUQuotaRaw(quota int, period int) string {
	return fmt.Sprintf("%d %d", quota, period)
}

func IOMax(major, minor int, rbps, wbps, riops, wiops string) string {
	return fmt.Sprintf(
		"%d:%d rbps=%s wbps=%s riops=%s wiops=%s",
		major,
		minor,
		rbps,
		wbps,
		riops,
		wiops,
	)
}
