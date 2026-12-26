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
	if d.Brand == "" && d.Manufacturer == "" && d.Model == "" {
		if ctx.Err() != nil {
			return Device{}, ctx.Err()
		}
		return Device{}, fmt.Errorf("读取设备信息失败：请确认手机已连接并授权 USB 调试")
	}
	return d, nil
}
