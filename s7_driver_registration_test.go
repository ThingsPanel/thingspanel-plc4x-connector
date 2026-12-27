//go:build plc4x

package main

import "testing"

func TestS7DriverRegistered(t *testing.T) {
	if d, err := newPLCClient().driverManager.GetDriver("s7"); err != nil || d == nil {
		t.Fatalf("s7 driver not registered: %v", err)
	}
}
