package core

import (
	"context"
	"fmt"
	"strings"
)

func listPackages(ctx context.Context, sh Shell, command string) (map[string]bool, error) {
	out, err := sh.Shell(ctx, command)
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "package:") {
			continue
		}
		pkg := strings.TrimSpace(strings.TrimPrefix(line, "package:"))
		if pkg != "" {
			set[pkg] = true
		}
	}
	return set, nil
}

// ListPackageStates classifies every package retained for user 0.
// It uses `cmd package list packages` rather than `pm list packages`:
// on HyperOS 3 (Redmi K60 Pro) the latter exits 255 with no output, while the
// cmd form works and lists all packages.
func ListPackageStates(ctx context.Context, sh Shell) (map[string]string, error) {
	installed, err := listPackages(ctx, sh, "cmd package list packages --user 0")
	if err != nil {
		return nil, fmt.Errorf("读取已安装应用失败：%w", err)
	}
	all, err := listPackages(ctx, sh, "cmd package list packages -u --user 0")
	if err != nil {
		all = map[string]bool{}
		for p := range installed {
			all[p] = true
		}
	}
	disabled, _ := listPackages(ctx, sh, "cmd package list packages -d --user 0")
	states := make(map[string]string, len(all))
	for p := range all {
		states[p] = StateUninstalledRetained
	}
	for p := range installed {
		states[p] = StateInstalled
	}
	for p := range disabled {
		if installed[p] {
			states[p] = StateDisabled
		}
	}
	return states, nil
}
