package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/YH-Chen-Eternity/rootless-tune/internal/catalog"
)

type progressTracker struct {
	fn    ProgressFunc
	total int
	done  int
}

func newProgressTracker(fn ProgressFunc, total int) *progressTracker {
	if total < 1 {
		total = 1
	}
	return &progressTracker{fn: fn, total: total}
}

func (p *progressTracker) step(msg string) {
	if p == nil || p.fn == nil {
		return
	}
	pct := p.done * 100 / p.total
	if pct > 100 {
		pct = 100
	}
	p.fn(pct, msg)
	p.done++
}

// Optimize executes the selected categories, saves a snapshot before changing
// anything, and verifies each change afterwards.
func Optimize(
	ctx context.Context,
	sh Shell,
	serial string,
	telemetryCat, adsCat catalog.Catalog,
	opts Options,
	storeDir string,
	progress ProgressFunc,
) (*Snapshot, error) {
	if !opts.Telemetry && !opts.Ads && !opts.Performance && !opts.Dexopt {
		return nil, fmt.Errorf("请至少选择一项优化")
	}
	report := func(pct int, msg string) {
		if progress != nil {
			progress(pct, msg)
		}
	}
	report(2, "正在读取手机信息...")
	plan, err := BuildPlan(ctx, sh, serial, telemetryCat, adsCat)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	snap := &Snapshot{
		ID:        now.Format("20060102-150405"),
		Version:   1,
		CreatedAt: now.Format(time.RFC3339),
		Device:    plan.Device,
	}

	var selected []PackageTask
	if opts.Telemetry {
		selected = append(selected, plan.Telemetry...)
	}
	if opts.Ads {
		selected = append(selected, plan.Ads...)
	}
	for _, t := range selected {
		if !t.ActionNeeded {
			continue
		}
		snap.Packages = append(snap.Packages, PackageChange{
			Package:   t.Entry.Package,
			Name:      t.Entry.Name,
			EntryID:   t.Entry.ID,
			Category:  t.Entry.Category,
			Requires:  t.Entry.Requires,
			Verified:  t.Entry.Verified,
			PrevState: t.State,
		})
	}

	readPrev := func(specs []SettingSpec) error {
		for _, sp := range specs {
			out, err := sh.Shell(ctx, fmt.Sprintf("settings get %s %s", sp.Namespace, sp.Key))
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				return fmt.Errorf("读取设置 %s/%s 失败：%w", sp.Namespace, sp.Key, err)
			}
			prev := strings.TrimSpace(out)
			existed := prev != "" && prev != "null"
			if !existed {
				prev = "null"
			}
			snap.Settings = append(snap.Settings, SettingChange{
				Namespace: sp.Namespace,
				Key:       sp.Key,
				Label:     sp.Label,
				Value:     sp.Value,
				Prev:      prev,
				Existed:   existed,
			})
		}
		return nil
	}
	if opts.Telemetry {
		if err := readPrev(telemetrySettings); err != nil {
			return snap, err
		}
	}
	if opts.Performance {
		if err := readPrev(perfSettings); err != nil {
			return snap, err
		}
	}

	if storeDir != "" {
		if err := SaveSnapshot(storeDir, snap); err != nil {
			return nil, fmt.Errorf("保存备份快照失败：%w", err)
		}
	}
	report(5, fmt.Sprintf("已备份当前状态（快照 %s）", snap.ID))

	total := len(snap.Packages) + len(snap.Settings)
	if opts.Performance {
		total++ // cache trim
	}
	if opts.Dexopt {
		total++ // ART compilation
	}
	tracker := newProgressTracker(progress, total)

	// 1. Uninstall/disable selected system components.
	for i := range snap.Packages {
		pc := &snap.Packages[i]
		if ctx.Err() != nil {
			return snap, ctx.Err()
		}
		tracker.step(fmt.Sprintf("处理：%s（%s）", pc.Name, pc.Package))
		if reason, ok := ProtectedPackages[pc.Package]; ok {
			pc.ActionTaken = "skipped"
			pc.Message = "核心组件受保护，已跳过：" + reason
			continue
		}
		out, err := sh.Shell(ctx, "pm uninstall --user 0 "+pc.Package)
		if err == nil && strings.Contains(out, "Success") {
			pc.ActionTaken = "uninstalled"
			continue
		}
		uninstallMsg := combine(out, err)
		out2, err2 := sh.Shell(ctx, "pm disable-user --user 0 "+pc.Package)
		if err2 == nil && !isFailureOutput(out2) {
			pc.ActionTaken = "disabled"
			pc.Message = "卸载未成功，已改为停用"
			continue
		}
		pc.ActionTaken = "failed"
		pc.Message = trimMsg(uninstallMsg, combine(out2, err2))
		if pc.Requires == "dhizuku-or-root" {
			pc.Message = appendMsg(pc.Message, "该组件受系统保护，需要手机端 TelemetryCleaner + Dhizuku 增强或 Root")
		}
	}

	// Verify package states.
	if len(snap.Packages) > 0 {
		states, stateErr := ListPackageStates(ctx, sh)
		for i := range snap.Packages {
			pc := &snap.Packages[i]
			if stateErr != nil {
				if pc.ActionTaken == "uninstalled" || pc.ActionTaken == "disabled" {
					pc.Message = appendMsg(pc.Message, "未能复核组件状态")
				}
				continue
			}
			st := states[pc.Package]
			if st == "" {
				st = StateAbsent
			}
			pc.ResultState = st
			switch pc.ActionTaken {
			case "uninstalled":
				if st == StateInstalled || st == StateDisabled {
					pc.ActionTaken = "failed"
					pc.Message = appendMsg(pc.Message, "校验失败：卸载后组件仍然存在")
				}
			case "disabled":
				if st != StateDisabled {
					pc.ActionTaken = "failed"
					pc.Message = appendMsg(pc.Message, "校验失败：停用后状态为 "+st)
				}
			}
		}
	}

	// 2. System settings.
	for i := range snap.Settings {
		sc := &snap.Settings[i]
		if ctx.Err() != nil {
			return snap, ctx.Err()
		}
		tracker.step("设置：" + sc.Label)
		out, err := sh.Shell(ctx, fmt.Sprintf("settings put %s %s %s", sc.Namespace, sc.Key, sc.Value))
		if err != nil || isFailureOutput(out) {
			sc.Result = "failed"
			sc.Message = trimMsg(combine(out, err))
			continue
		}
		got, gerr := sh.Shell(ctx, fmt.Sprintf("settings get %s %s", sc.Namespace, sc.Key))
		if gerr != nil || strings.TrimSpace(got) != sc.Value {
			sc.Result = "failed"
			sc.Message = trimMsg("写入后校验不一致，当前值："+strings.TrimSpace(got), combine("", gerr))
			continue
		}
		sc.Result = "ok"
	}

	// 3. Performance tasks.
	if opts.Performance {
		if ctx.Err() != nil {
			return snap, ctx.Err()
		}
		tracker.step("清理应用缓存...")
		beforeOut, _ := sh.Shell(ctx, "df -k /data")
		before, okBefore := parseAvailableKB(beforeOut)
		trimOut, trimErr := sh.Shell(ctx, "cmd package trim-caches 999999999999")
		afterOut, _ := sh.Shell(ctx, "df -k /data")
		after, okAfter := parseAvailableKB(afterOut)
		if trimErr != nil || isFailureOutput(trimOut) {
			snap.CacheNote = "清理缓存失败：" + trimMsg(combine(trimOut, trimErr))
		} else if okBefore && okAfter && after > before {
			snap.CacheFreedKB = after - before
			snap.CacheNote = "已清理应用缓存"
		} else {
			snap.CacheNote = "已清理应用缓存"
		}

	}

	// 4. Optional ART compilation (off by default in the UI).
	if opts.Dexopt {
		if ctx.Err() != nil {
			return snap, ctx.Err()
		}
		tracker.step("正在运行 ART 编译优化（可能需要几分钟，请保持手机连接）...")
		dexOut, dexErr := sh.Shell(ctx, "cmd package bg-dexopt-job")
		if ctx.Err() != nil {
			return snap, ctx.Err()
		}
		if dexErr != nil || isFailureOutput(dexOut) {
			snap.DexoptRan = false
			snap.DexoptMessage = trimMsg(combine(dexOut, dexErr))
			if snap.DexoptMessage == "" {
				snap.DexoptMessage = "ART 编译优化未成功"
			}
		} else {
			snap.DexoptRan = true
			snap.DexoptMessage = lastNonEmptyLine(dexOut)
			if snap.DexoptMessage == "" {
				snap.DexoptMessage = "ART 编译优化完成"
			}
		}
	}

	snap.Completed = true
	if storeDir != "" {
		if err := SaveSnapshot(storeDir, snap); err != nil {
			return snap, fmt.Errorf("保存优化结果失败：%w", err)
		}
	}
	report(100, "优化完成")
	return snap, nil
}
