//go:build linux

package cgroupv2

import "errors"

var (
	ErrInvalidPID = errors.New("invalid pid")
)
