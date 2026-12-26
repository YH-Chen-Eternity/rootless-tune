//go:build !windows

package adb

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestListDevicesParsesOutput(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "adb")
	body := `#!/bin/sh
if [ "$1" = "devices" ]; then
  printf 'List of devices attached\n'
  printf 'SER123\tdevice product:socrates model:22127RK46C device:socrates transport_id:1\n'
fi
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	devices, err := ListDevices(context.Background(), script)
	if err != nil {
		t.Fatalf("ListDevices error: %v", err)
	}
	if len(devices) != 1 || devices[0].Serial != "SER123" || devices[0].State != "device" {
		t.Fatalf("unexpected devices: %+v", devices)
	}
	if devices[0].Fields["model"] != "22127RK46C" {
		t.Fatalf("fields = %v", devices[0].Fields)
	}
	selected, err := SelectDevice(context.Background(), script)
	if err != nil || selected.Serial != "SER123" {
		t.Fatalf("SelectDevice = %+v, %v", selected, err)
	}
}

func TestSelectDeviceErrors(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "adb")
	body := `#!/bin/sh
if [ "$1" = "devices" ]; then
  printf 'List of devices attached\n'
  printf 'SER123\tunauthorized\n'
fi
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := SelectDevice(context.Background(), script); err == nil {
		t.Fatal("expected error for unauthorized device")
	}
}
