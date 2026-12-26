package core

import (
	"context"
	"fmt"
	"strings"
)

func getProp(ctx context.Context, sh Shell, key string) string {
	out, err := sh.Shell(ctx, "getprop "+key)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// DetectDevice reads a small set of properties using one getprop call per key
// (some ROMs block bulk getprop enumeration).
func DetectDevice(ctx context.Context, sh Shell, serial string) (Device, error) {
	d := Device{Serial: serial}
	d.Brand = getProp(ctx, sh, "ro.product.brand")
	d.Manufacturer = getProp(ctx, sh, "ro.product.manufacturer")
	d.Model = getProp(ctx, sh, "ro.product.model")
	d.Codename = getProp(ctx, sh, "ro.product.device")
	d.Release = getProp(ctx, sh, "ro.build.version.release")
	d.SDK = getProp(ctx, sh, "ro.build.version.sdk")
	d.ROMName = getProp(ctx, sh, "ro.miui.ui.version.name")
	d.Build = getProp(ctx, sh, "ro.build.version.incremental")
	if d.Release == "" || d.SDK == "" {
		// HyperOS 3 blocks the release/sdk getprop keys (exit 255, empty output).
		// The framework package's versionName/minSdk are a reliable fallback.
		if out, err := sh.Shell(ctx, "dumpsys package android"); err == nil {
			rel, sdk := parseDumpsysAndroidVersion(out)
			if d.Release == "" {
				d.Release = rel
			}
			if d.SDK == "" {
				d.SDK = sdk
			}
		}
	}
	if d.Brand == "" && d.Manufacturer == "" && d.Model == "" {
		if ctx.Err() != nil {
			return Device{}, ctx.Err()
		}
		return Device{}, fmt.Errorf("读取设备信息失败：请确认手机已连接并授权 USB 调试")
	}
	return d, nil
}

// parseDumpsysAndroidVersion extracts the framework versionName and targetSdk
// from `dumpsys package android`.
func parseDumpsysAndroidVersion(out string) (release, sdk string) {
	for _, line := range strings.Split(out, "\n") {
		t := strings.TrimSpace(line)
		if release == "" && strings.HasPrefix(t, "versionName=") {
			release = strings.TrimSpace(strings.TrimPrefix(t, "versionName="))
		}
		if sdk == "" {
			if idx := strings.Index(t, "targetSdk="); idx >= 0 {
				rest := t[idx+len("targetSdk="):]
				if fields := strings.Fields(rest); len(fields) > 0 {
					sdk = fields[0]
				}
			}
		}
	}
	return release, sdk
}
