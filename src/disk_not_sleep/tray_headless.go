//go:build !windows && !cgo

package main

import "context"

const trayAvailable = false

func runWithTray(_ context.Context, cancel context.CancelFunc, _ DiskNotSleepConfig, _, _ string) {
	cancel()
}
