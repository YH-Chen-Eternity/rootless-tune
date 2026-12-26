package core

import (
	"context"
	"fmt"
	"strings"
)

// Restore reverts packages and settings recorded in snap. It verifies the
// resulting state and never touches anything that was not changed.
func Restore(ctx context.Context, sh Shell, snap *Snapshot, progress ProgressFunc) (*RestoreReport, error) {
	report := &RestoreReport{}
	var changes []*PackageChange
	for i := range snap.Packages {
		pc := &snap.Packages[i]
		if pc.ActionTaken != "uninstalled" && pc.ActionTaken != "disabled" {
			continue
		}
		if pc.PrevState != StateInstalled && pc.PrevState != StateDisabled {
			continue
		}
		changes = append(changes, pc)
	}
	total := len(changes) + len(snap.Settings)
	tracker := newProgressTracker(progress, total)
	states, err := ListPackageStates(ctx, sh)
	if err != nil {
		return nil, err
	}
	for _, pc := range changes {
		if ctx.Err() != nil {
			return report, ctx.Err()
		}
		tracker.step(fmt.Sprintf("还原：%s（%s）", pc.Name, pc.Package))
		res := RestorePackageResult{Package: pc.Package, Name: pc.Name, Target: pc.PrevState}
		st := states[pc.Package]
		if st == "" {
			st = StateAbsent
		}
		if st != StateInstalled && st != StateDisabled {
			out, err := sh.Shell(ctx, "cmd package install-existing --user 0 "+pc.Package)
			if err != nil || isFailureOutput(out) {
				res.Result = "failed"
				res.Message = trimMsg("恢复安装失败", combine(out, err))
				report.Packages = append(report.Packages, res)
				continue
			}
			st = StateInstalled
		}
		if pc.PrevState == StateInstalled {
			if st == StateDisabled {
				out, err := sh.Shell(ctx, "pm enable --user 0 "+pc.Package)
				if err != nil || isFailureOutput(out) {
					res.Result = "failed"
					res.Message = trimMsg("重新启用失败", combine(out, err))
					report.Packages = append(report.Packages, res)
					continue
				}
			}
		} else { // originally disabled
			if st == StateInstalled || st == StateDisabled {
				out, err := sh.Shell(ctx, "pm disable-user --user 0 "+pc.Package)
				if err != nil || isFailureOutput(out) {
					res.Result = "failed"
					res.Message = trimMsg("恢复停用状态失败", combine(out, err))
					report.Packages = append(report.Packages, res)
					continue
				}
			}
		}
		res.Result = "ok"
		report.Packages = append(report.Packages, res)
	}

	if len(report.Packages) > 0 {
		finalStates, stateErr := ListPackageStates(ctx, sh)
		if stateErr == nil {
			for i := range report.Packages {
				r := &report.Packages[i]
				if r.Result != "ok" {
					continue
				}
				st := finalStates[r.Package]
				if st == "" {
					st = StateAbsent
				}
				if st != r.Target {
					r.Result = "failed"
					r.Message = appendMsg(r.Message, "恢复后校验状态不符，当前："+st)
				}
			}
		}
	}

	for i := range snap.Settings {
		sc := &snap.Settings[i]
		if ctx.Err() != nil {
			return report, ctx.Err()
		}
		tracker.step("还原设置：" + sc.Label)
		res := RestoreSettingResult{Namespace: sc.Namespace, Key: sc.Key, Label: sc.Label, Value: sc.Prev}
		var out string
		var serr error
		expected := sc.Prev
		if sc.Existed {
			out, serr = sh.Shell(ctx, fmt.Sprintf("settings put %s %s %s", sc.Namespace, sc.Key, sc.Prev))
		} else {
			expected = "null"
			out, serr = sh.Shell(ctx, fmt.Sprintf("settings delete %s %s", sc.Namespace, sc.Key))
		}
		if serr != nil || isFailureOutput(out) {
			res.Result = "failed"
			res.Message = trimMsg(combine(out, serr))
			report.Settings = append(report.Settings, res)
			continue
		}
		got, gerr := sh.Shell(ctx, fmt.Sprintf("settings get %s %s", sc.Namespace, sc.Key))
		if gerr != nil || strings.TrimSpace(got) != expected {
			res.Result = "failed"
			res.Message = trimMsg("还原后校验不一致，当前值："+strings.TrimSpace(got), combine("", gerr))
			report.Settings = append(report.Settings, res)
			continue
		}
		res.Result = "ok"
		report.Settings = append(report.Settings, res)
	}
	if progress != nil {
		progress(100, "还原完成")
	}
	return report, nil
}
