package main

import (
	"context"
	"encoding/json"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"testing"
)

func TestS7ReadOnlyConfiguration(t *testing.T) {
	cfg := map[string]any{"connection_string": "s7://192.0.2.10?remote-rack=0&remote-slot=1&controller-type=S7_1200", "tags": []any{map[string]any{"name": "counter", "address": "%DB1:0:DINT", "writable": false}, map[string]any{"name": "temperature", "address": "%DB1:4:REAL", "writable": false}}}
	parsed, e := parsePLCConfig(cfg)
	if e != nil || len(parsed.Tags) != 2 || parsed.Tags[0].Writable || parsed.Tags[1].Writable {
		t.Fatalf("parse %#v %v", parsed, e)
	}
	b, e := json.Marshal(cfg)
	if e != nil {
		t.Fatal(e)
	}
	h := newHandler()
	r, e := h.ListDevices(context.Background(), sdk.DeviceListRequest{Voucher: string(b), Page: 1, PageSize: 10})
	if e != nil || r.Total != 1 {
		t.Fatalf("list %#v %v", r, e)
	}
	if e = h.OnDeviceAdd(context.Background(), sdk.DeviceAddRequest{DeviceID: "fixture", DeviceConfig: cfg}); e != nil {
		t.Fatal(e)
	}
	if _, e = h.OnCommand(context.Background(), sdk.CommandRequest{DeviceID: "fixture", Command: map[string]any{"write": map[string]any{"tag": "counter", "value": 1}}}); e == nil {
		t.Fatal("read-only tag unexpectedly accepted write")
	}
	if e = h.OnDeviceDelete(context.Background(), sdk.DeviceDeleteRequest{DeviceID: "fixture"}); e != nil || len(h.boundDevices()) != 0 {
		t.Fatalf("unbind %v", e)
	}
}
