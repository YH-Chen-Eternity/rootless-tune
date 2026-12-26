package adb

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Client executes adb shell commands against one device.
type Client struct {
	Path   string
	Serial string
}

// Shell runs a single command through `adb shell` and returns trimmed stdout.
func (c *Client) Shell(ctx context.Context, command string) (string, error) {
	return Run(ctx, c.Path, "-s", c.Serial, "shell", command)
}

// Run executes the adb binary directly, without a local shell.
func Run(ctx context.Context, adbPath string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, adbPath, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	hideWindow(cmd)
	err := cmd.Run()
	out := strings.TrimSpace(stdout.String())
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = out
		}
		if msg != "" {
			return out, fmt.Errorf("%w: %s", err, msg)
		}
		return out, err
	}
	return out, nil
}

// DeviceEntry is one line of `adb devices -l`.
type DeviceEntry struct {
	Serial string
	State  string
	Fields map[string]string
}

// ListDevices lists devices known to the local adb server.
func ListDevices(ctx context.Context, adbPath string) ([]DeviceEntry, error) {
	out, err := Run(ctx, adbPath, "devices", "-l")
	if err != nil {
		return nil, err
	}
	var devices []DeviceEntry
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "List of devices") || strings.HasPrefix(line, "*") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		d := DeviceEntry{Serial: fields[0], State: fields[1], Fields: map[string]string{}}
		for _, f := range fields[2:] {
			if k, v, ok := strings.Cut(f, ":"); ok {
				d.Fields[k] = v
			}
		}
		devices = append(devices, d)
	}
	return devices, nil
}

// SelectDevice returns the first device in the "device" state. It returns
// user-facing Chinese errors describing common connection problems.
func SelectDevice(ctx context.Context, adbPath string) (DeviceEntry, error) {
	devices, err := ListDevices(ctx, adbPath)
	if err != nil {
		return DeviceEntry{}, fmt.Errorf("启动 adb 失败：%w", err)
	}
	if len(devices) == 0 {
		return DeviceEntry{}, fmt.Errorf("未检测到手机。请用数据线连接手机，打开「开发者选项 → USB 调试」，连接后点击手机上的「允许」")
	}
	for _, d := range devices {
		if d.State == "device" {
			return d, nil
		}
	}
	for _, d := range devices {
		switch d.State {
		case "unauthorized":
			return DeviceEntry{}, fmt.Errorf("手机尚未授权 USB 调试：请在手机弹窗中点击「允许」，然后重试")
		case "offline":
			return DeviceEntry{}, fmt.Errorf("设备处于离线状态：请重新插拔数据线，或重启手机后重试")
		default:
			return DeviceEntry{}, fmt.Errorf("设备状态异常（%s）：请确认已开启 USB 调试并允许本电脑", d.State)
		}
	}
	return DeviceEntry{}, fmt.Errorf("未找到可用设备")
}
