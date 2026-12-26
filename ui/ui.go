//go:build windows

package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"

	"github.com/YH-Chen-Eternity/rootless-tune/internal/adb"
	"github.com/YH-Chen-Eternity/rootless-tune/internal/appdata"
	"github.com/YH-Chen-Eternity/rootless-tune/internal/catalog"
	"github.com/YH-Chen-Eternity/rootless-tune/internal/core"
)

var uiFont = Font{Family: "Microsoft YaHei UI", PointSize: 9}

type App struct {
	mw *walk.MainWindow

	deviceBox   *walk.TextEdit
	statusLabel *walk.TextLabel
	logBox      *walk.TextEdit
	progress    *walk.ProgressBar
	cbTelemetry *walk.CheckBox
	cbAds       *walk.CheckBox
	cbPerf      *walk.CheckBox
	cbArt       *walk.CheckBox
	btnRefresh  *walk.PushButton
	btnOptimize *walk.PushButton
	btnRestore  *walk.PushButton

	busy         bool
	deviceOK     bool
	adbPath      string
	serial       string
	storeDir     string
	cacheDir     string
	logText      string
	telemetryCat catalog.Catalog
	adsCat       catalog.Catalog
	plan         *core.Plan
}

// Run creates and shows the main window. It blocks until the window closes.
func Run() error {
	app := &App{}
	cfg, err := appdata.Dir()
	if err != nil {
		return err
	}
	cache, err := appdata.CacheDir()
	if err != nil {
		return err
	}
	app.storeDir = cfg
	app.cacheDir = cache
	tele, ads, err := catalog.Load()
	if err != nil {
		return err
	}
	app.telemetryCat = tele
	app.adsCat = ads
	app.adbPath = adb.FindADB(cache)
	if err := app.buildWindow(); err != nil {
		return err
	}
	app.mw.Synchronize(func() {
		app.onRefreshClicked()
	})
	app.mw.Run()
	return nil
}

func (a *App) buildWindow() error {
	err := MainWindow{
		AssignTo: &a.mw,
		Title:    "RootlessTune · 安卓免 Root 优化助手",
		MinSize:  Size{Width: 740, Height: 600},
		Size:     Size{Width: 820, Height: 700},
		Font:     uiFont,
		Layout: VBox{
			Margins: Margins{Left: 16, Top: 14, Right: 16, Bottom: 14},
			Spacing: 8,
		},
		Children: []Widget{
			TextLabel{
				Text: "RootlessTune",
				Font: Font{Family: "Microsoft YaHei UI", PointSize: 15, Bold: true},
			},
			TextLabel{
				Text: "免 Root 优化手机：只处理系统遥测、系统广告组件和性能设置，不碰任何个人 App。",
				Font: uiFont,
			},
			TextEdit{
				AssignTo: &a.deviceBox,
				ReadOnly: true,
				MinSize:  Size{Height: 62},
				Text:     "正在检测设备...",
				Font:     uiFont,
			},
			GroupBox{
				Title: "一键优化（可单独勾选）",
				Layout: VBox{
					Margins: Margins{Left: 12, Top: 8, Right: 12, Bottom: 10},
					Spacing: 6,
				},
				Children: []Widget{
					CheckBox{
						AssignTo: &a.cbTelemetry,
						Text:     "去除遥测：运营商自注册、系统遥测/日志上报组件，并关闭系统上报开关",
						Checked:  true,
						Font:     uiFont,
					},
					CheckBox{
						AssignTo: &a.cbAds,
						Text:     "去除广告：系统广告/推广组件（卸载失败会自动改为停用）",
						Checked:  true,
						Font:     uiFont,
					},
					CheckBox{
						AssignTo: &a.cbPerf,
						Text:     "优化性能配置：动画 0.5、关闭后台 Wi-Fi 扫描、清理缓存",
						Checked:  true,
						Font:     uiFont,
					},
					CheckBox{
						AssignTo: &a.cbArt,
						Text:     "运行 ART 编译优化（耗时约数分钟，期间手机微热；默认不选）",
						Checked:  false,
						Font:     uiFont,
					},
					Composite{
						Layout: HBox{MarginsZero: true, Spacing: 8},
						Children: []Widget{
							PushButton{
								AssignTo:  &a.btnRefresh,
								Text:      "刷新设备",
								MinSize:   Size{Width: 110},
								OnClicked: func() { a.onRefreshClicked() },
								Font:      uiFont,
							},
							PushButton{
								AssignTo:  &a.btnOptimize,
								Text:      "一键优化",
								MinSize:   Size{Width: 120},
								OnClicked: func() { a.onOptimizeClicked() },
								Font:      uiFont,
							},
							PushButton{
								AssignTo:  &a.btnRestore,
								Text:      "还原上次优化",
								MinSize:   Size{Width: 130},
								OnClicked: func() { a.onRestoreClicked() },
								Font:      uiFont,
							},
						},
					},
					TextLabel{
						Text: "说明：ART 编译优化需要手动勾选，可能耗时数分钟，期间请保持手机连接。",
						Font: uiFont,
					},
				},
			},
			HSeparator{},
			TextLabel{
				AssignTo: &a.statusLabel,
				Text:     "准备就绪",
				Font:     uiFont,
			},
			ProgressBar{
				AssignTo: &a.progress,
				MinValue: 0,
				MaxValue: 100,
				Value:    0,
				MinSize:  Size{Height: 14},
			},
			TextEdit{
				AssignTo:      &a.logBox,
				ReadOnly:      true,
				VScroll:       true,
				HScroll:       false,
				StretchFactor: 1,
				MinSize:       Size{Height: 200},
				Font:          uiFont,
			},
		},
	}.Create()
	if err != nil {
		return err
	}
	a.setBusy(false, "准备就绪")
	return nil
}

func (a *App) setBusy(busy bool, status string) {
	a.busy = busy
	if a.btnRefresh != nil {
		a.btnRefresh.SetEnabled(!busy)
	}
	if a.btnOptimize != nil {
		a.btnOptimize.SetEnabled(!busy && a.deviceOK)
	}
	if a.btnRestore != nil {
		a.btnRestore.SetEnabled(!busy && core.HasLastSnapshot(a.storeDir))
	}
	for _, cb := range []*walk.CheckBox{a.cbTelemetry, a.cbAds, a.cbPerf, a.cbArt} {
		if cb != nil {
			cb.SetEnabled(!busy)
		}
	}
	if status != "" && a.statusLabel != nil {
		_ = a.statusLabel.SetText(status)
	}
}

func (a *App) clearLog() {
	a.logText = ""
	if a.logBox != nil {
		_ = a.logBox.SetText("")
	}
}

func crlf(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\n", "\r\n")
}

func (a *App) setDeviceText(text string) {
	if a.deviceBox != nil {
		_ = a.deviceBox.SetText(crlf(text))
	}
}

func (a *App) appendLog(line string) {
	if a.logText == "" {
		a.logText = line
	} else {
		a.logText += "\n" + line
	}
	if a.logBox != nil {
		_ = a.logBox.SetText(crlf(a.logText))
		l := a.logBox.TextLength()
		a.logBox.SetTextSelection(l, l)
		a.logBox.ScrollToCaret()
	}
}

func (a *App) onRefreshClicked() {
	if a.busy {
		return
	}
	if a.adbPath == "" {
		a.adbPath = adb.FindADB(a.cacheDir)
	}
	if a.adbPath == "" {
		res := walk.MsgBox(
			a.mw,
			"需要 ADB",
			"未找到 adb。是否自动下载 Google 官方 platform-tools（约 8 MB）到本机？\n下载后仅保存在本机，用于连接手机。",
			walk.MsgBoxIconQuestion|walk.MsgBoxYesNo,
		)
		if res == walk.DlgCmdYes {
			a.startDownloadADB()
			return
		}
		a.deviceOK = false
		a.serial = ""
		a.plan = nil
		if a.deviceBox != nil {
			a.setDeviceText("未找到 adb")
		}
		a.clearLog()
		a.appendLog("未找到 adb。请安装 Android SDK platform-tools 并加入 PATH，然后点击「刷新设备」。")
		a.setBusy(false, "未找到 adb")
		return
	}
	a.startRefresh()
}

func (a *App) startDownloadADB() {
	a.setBusy(true, "正在下载 adb（Google 官方）...")
	_ = a.progress.SetMarqueeMode(false)
	a.progress.SetValue(0)
	a.clearLog()
	a.appendLog("正在从 Google 官方下载 platform-tools...")
	cache := a.cacheDir
	go func() {
		path, err := adb.DownloadPlatformTools(context.Background(), cache, func(done, total int64) {
			if total <= 0 {
				return
			}
			pct := int(done * 100 / total)
			if pct > 100 {
				pct = 100
			}
			a.mw.Synchronize(func() {
				a.progress.SetValue(pct)
				_ = a.statusLabel.SetText(fmt.Sprintf("正在下载 adb... %d%%", pct))
			})
		})
		a.mw.Synchronize(func() {
			if err != nil {
				a.setBusy(false, "下载 adb 失败")
				a.appendLog("下载 adb 失败：" + err.Error())
				walk.MsgBox(
					a.mw,
					"下载失败",
					"无法下载 adb：\n"+err.Error()+"\n\n请检查网络，或手动安装 platform-tools 后重试。",
					walk.MsgBoxIconWarning|walk.MsgBoxOK,
				)
				return
			}
			a.adbPath = path
			a.appendLog("adb 已就绪：" + path)
			a.setBusy(false, "adb 已就绪")
			a.startRefresh()
		})
	}()
}

func (a *App) startRefresh() {
	a.setBusy(true, "正在检测设备...")
	_ = a.progress.SetMarqueeMode(false)
	a.progress.SetValue(0)
	adbPath := a.adbPath
	a.setDeviceText("正在检测设备...")
	go func() {
		dev, err := adb.SelectDevice(context.Background(), adbPath)
		if err != nil {
			a.mw.Synchronize(func() {
				a.deviceOK = false
				a.serial = ""
				a.plan = nil
				a.setDeviceText("未检测到可用设备")
				a.clearLog()
				a.appendLog("检测设备失败：" + err.Error())
				a.setBusy(false, "未检测到设备")
			})
			return
		}
		client := &adb.Client{Path: adbPath, Serial: dev.Serial}
		plan, err := core.BuildPlan(context.Background(), client, dev.Serial, a.telemetryCat, a.adsCat)
		if err != nil {
			a.mw.Synchronize(func() {
				a.deviceOK = false
				a.serial = ""
				a.plan = nil
				a.setDeviceText("读取设备信息失败")
				a.clearLog()
				a.appendLog("读取设备信息失败：" + err.Error())
				a.setBusy(false, "设备读取失败")
			})
			return
		}
		a.mw.Synchronize(func() {
			a.deviceOK = true
			a.serial = dev.Serial
			a.plan = &plan
			a.setDeviceText(formatDeviceBox(plan.Device))
			a.clearLog()
			a.appendLog(formatPreview(&plan))
			a.setBusy(false, "设备已连接")
		})
	}()
}

func (a *App) onOptimizeClicked() {
	if a.busy {
		return
	}
	if a.serial == "" || a.plan == nil {
		walk.MsgBox(a.mw, "提示", "请先连接手机并点击「刷新设备」。", walk.MsgBoxIconInformation|walk.MsgBoxOK)
		return
	}
	opts := core.Options{
		Telemetry:   a.cbTelemetry.Checked(),
		Ads:         a.cbAds.Checked(),
		Performance: a.cbPerf.Checked(),
		Dexopt:      a.cbArt.Checked(),
	}
	if !opts.Telemetry && !opts.Ads && !opts.Performance && !opts.Dexopt {
		walk.MsgBox(a.mw, "提示", "请至少勾选一项优化。", walk.MsgBoxIconInformation|walk.MsgBoxOK)
		return
	}
	var summary strings.Builder
	summary.WriteString("将执行以下优化：\n")
	if opts.Telemetry {
		summary.WriteString(fmt.Sprintf("· 去除遥测：%d 个组件 + 2 个上报开关\n", countNeeded(a.plan.Telemetry)))
	}
	if opts.Ads {
		summary.WriteString(fmt.Sprintf("· 去除广告：%d 个组件\n", countNeeded(a.plan.Ads)))
	}
	if opts.Performance {
		summary.WriteString("· 优化性能配置：动画 0.5、关闭 Wi-Fi 后台扫描、清理缓存\n")
	}
	if opts.Dexopt {
		summary.WriteString("· ART 编译优化：耗时约数分钟，期间请保持手机连接\n")
	}
	summary.WriteString("\n操作前会自动备份，可随时点击「还原上次优化」。\n卸载系统组件会清除该组件在主用户空间中的数据（不影响你的个人 App 数据）。\n\n继续吗？")
	res := walk.MsgBox(a.mw, "确认优化", summary.String(), walk.MsgBoxIconQuestion|walk.MsgBoxYesNo)
	if res != walk.DlgCmdYes {
		return
	}
	a.setBusy(true, "正在优化...")
	_ = a.progress.SetMarqueeMode(false)
	a.progress.SetValue(0)
	a.appendLog("\n===== 开始优化 =====")
	adbPath := a.adbPath
	serial := a.serial
	go func() {
		client := &adb.Client{Path: adbPath, Serial: serial}
		snap, err := core.Optimize(
			context.Background(), client, serial, a.telemetryCat, a.adsCat,
			opts, a.storeDir,
			func(pct int, msg string) {
				a.mw.Synchronize(func() {
					if strings.Contains(msg, "ART 编译") {
						_ = a.progress.SetMarqueeMode(true)
					} else {
						_ = a.progress.SetMarqueeMode(false)
						a.progress.SetValue(pct)
					}
					_ = a.statusLabel.SetText(msg)
					a.appendLog("· " + msg)
				})
			},
		)
		a.mw.Synchronize(func() {
			_ = a.progress.SetMarqueeMode(false)
			a.progress.SetValue(100)
			if err != nil {
				a.appendLog("优化出错：" + err.Error())
				a.setBusy(false, "优化未完成")
				walk.MsgBox(a.mw, "优化未完成", err.Error(), walk.MsgBoxIconWarning|walk.MsgBoxOK)
				return
			}
			a.appendLog(formatSnapshotResult(snap))
			a.appendLog("提示：建议约 15 秒后重启手机，让组件卸载状态落盘；性能设置无需重启即可生效。")
			a.setBusy(false, "优化完成，建议约 15 秒后重启手机")
			walk.MsgBox(
				a.mw,
				"优化完成",
				fmt.Sprintf("优化已完成。\n快照 ID：%s\n\n建议约 15 秒后重启手机；如需回退，可点击「还原上次优化」。", snap.ID),
				walk.MsgBoxIconInformation|walk.MsgBoxOK,
			)
		})
	}()
}

func (a *App) onRestoreClicked() {
	if a.busy {
		return
	}
	if a.serial == "" {
		walk.MsgBox(a.mw, "提示", "请先连接手机并点击「刷新设备」，再执行还原。", walk.MsgBoxIconInformation|walk.MsgBoxOK)
		return
	}
	snap, err := core.LoadLastSnapshot(a.storeDir)
	if err != nil {
		walk.MsgBox(a.mw, "提示", err.Error(), walk.MsgBoxIconInformation|walk.MsgBoxOK)
		return
	}
	res := walk.MsgBox(
		a.mw,
		"还原上次优化",
		fmt.Sprintf("将按快照 %s 还原系统组件和设置。\n缓存清理和 ART 编译无需还原。\n\n继续吗？", snap.ID),
		walk.MsgBoxIconQuestion|walk.MsgBoxYesNo,
	)
	if res != walk.DlgCmdYes {
		return
	}
	a.setBusy(true, "正在还原...")
	_ = a.progress.SetMarqueeMode(false)
	a.progress.SetValue(0)
	a.appendLog("\n===== 开始还原（快照 " + snap.ID + "）=====")
	adbPath := a.adbPath
	serial := a.serial
	go func() {
		client := &adb.Client{Path: adbPath, Serial: serial}
		report, rerr := core.Restore(context.Background(), client, snap, func(pct int, msg string) {
			a.mw.Synchronize(func() {
				a.progress.SetValue(pct)
				_ = a.statusLabel.SetText(msg)
				a.appendLog("· " + msg)
			})
		})
		a.mw.Synchronize(func() {
			if rerr != nil {
				a.appendLog("还原出错：" + rerr.Error())
				a.setBusy(false, "还原未完成")
				walk.MsgBox(a.mw, "还原未完成", rerr.Error(), walk.MsgBoxIconWarning|walk.MsgBoxOK)
				return
			}
			a.progress.SetValue(100)
			a.appendLog(formatRestoreReport(report))
			a.setBusy(false, "还原完成")
			walk.MsgBox(a.mw, "还原完成", "系统组件和设置已按备份恢复。", walk.MsgBoxIconInformation|walk.MsgBoxOK)
		})
	}()
}

func countNeeded(tasks []core.PackageTask) int {
	n := 0
	for _, t := range tasks {
		if t.ActionNeeded {
			n++
		}
	}
	return n
}

func formatDeviceBox(d core.Device) string {
	suffix := ""
	switch {
	case d.ROMName != "" && d.Build != "":
		suffix = " · " + d.ROMName + "（" + d.Build + "）"
	case d.ROMName != "":
		suffix = " · " + d.ROMName
	case d.Build != "":
		suffix = " · " + d.Build
	}
	release := d.Release
	if release == "" {
		release = "未知版本"
	}
	sdk := d.SDK
	if sdk == "" {
		sdk = "未知"
	}
	return fmt.Sprintf("机型：%s %s\n系统：Android %s（SDK %s）%s\n代号：%s    序列号：%s",
		d.Brand, d.Model, release, sdk, suffix, d.Codename, d.Serial)
}

func formatPreview(plan *core.Plan) string {
	var b strings.Builder
	fmt.Fprintf(&b, "已连接：%s %s（Android %s，%s）\n", plan.Device.Brand, plan.Device.Model, plan.Device.Release, plan.Device.Codename)
	b.WriteString("===== 优化内容预览 =====\n")
	writeTasks := func(title string, tasks []core.PackageTask) {
		var need []core.PackageTask
		for _, t := range tasks {
			if t.ActionNeeded {
				need = append(need, t)
			}
		}
		if len(need) == 0 {
			fmt.Fprintf(&b, "【%s】没有需要处理的组件\n", title)
			return
		}
		fmt.Fprintf(&b, "【%s】将处理 %d 项：\n", title, len(need))
		for i, t := range need {
			marks := []string{"已实测"}
			if !t.Entry.Verified {
				marks = []string{"未验证，请谨慎"}
			}
			if t.Entry.Requires == "dhizuku-or-root" {
				marks = append(marks, "受系统保护，可能需手机端 TelemetryCleaner + Dhizuku 或 Root")
			}
			fmt.Fprintf(&b, "  %d. %s · %s（%s）\n", i+1, t.Entry.Name, t.Entry.Package, strings.Join(marks, "；"))
		}
	}
	writeTasks("去除遥测", plan.Telemetry)
	writeTasks("去除广告", plan.Ads)
	b.WriteString("【优化性能配置】动画缩放 0.5 · 关闭后台 Wi-Fi 扫描 · 清理应用缓存\n")
	b.WriteString("【ART 编译优化】默认不执行（需要时请勾选，可能耗时数分钟）\n")
	return b.String()
}

func categoryLabel(c string) string {
	switch c {
	case catalog.CategoryTelemetry:
		return "遥测"
	case catalog.CategoryAds:
		return "广告"
	}
	return c
}

func formatSnapshotResult(s *core.Snapshot) string {
	var b strings.Builder
	b.WriteString("===== 优化结果（快照 " + s.ID + "）=====\n")
	if len(s.Packages) == 0 {
		b.WriteString("· 系统组件：没有需要处理的项\n")
	}
	statuses := map[string]string{
		"uninstalled": "已卸载",
		"disabled":    "已停用（卸载失败后降级）",
		"failed":      "失败",
		"skipped":     "已跳过",
	}
	for _, pc := range s.Packages {
		status := statuses[pc.ActionTaken]
		if status == "" {
			status = pc.ActionTaken
		}
		fmt.Fprintf(&b, "· [%s] %s（%s）：%s", categoryLabel(pc.Category), pc.Name, pc.Package, status)
		if pc.Message != "" {
			b.WriteString(" — " + pc.Message)
		}
		b.WriteString("\n")
	}
	for _, sc := range s.Settings {
		prev := sc.Prev
		if !sc.Existed {
			prev = "未设置"
		}
		if sc.Result == "ok" {
			fmt.Fprintf(&b, "· 设置：%s %s → %s\n", sc.Label, prev, sc.Value)
		} else {
			fmt.Fprintf(&b, "· 设置：%s 修改失败", sc.Label)
			if sc.Message != "" {
				b.WriteString(" — " + sc.Message)
			}
			b.WriteString("\n")
		}
	}
	if s.CacheNote != "" {
		if s.CacheFreedKB > 0 {
			fmt.Fprintf(&b, "· 缓存清理：%s（释放 %s）\n", s.CacheNote, formatSize(s.CacheFreedKB))
		} else {
			b.WriteString("· 缓存清理：" + s.CacheNote + "\n")
		}
	}
	if s.DexoptRan {
		b.WriteString("· ART 编译优化：已完成\n")
	} else if s.DexoptMessage != "" {
		b.WriteString("· ART 编译优化：未成功 — " + s.DexoptMessage + "\n")
	}
	return b.String()
}

func formatRestoreReport(r *core.RestoreReport) string {
	var b strings.Builder
	b.WriteString("\n===== 还原结果 =====\n")
	if len(r.Packages) == 0 && len(r.Settings) == 0 {
		b.WriteString("上次优化没有需要还原的更改。\n")
	}
	for _, p := range r.Packages {
		status := "已恢复"
		if p.Result != "ok" {
			status = "失败"
		}
		target := "已启用"
		if p.Target == core.StateDisabled {
			target = "停用状态"
		}
		fmt.Fprintf(&b, "· %s（%s）：%s（目标：%s）", p.Name, p.Package, status, target)
		if p.Message != "" {
			b.WriteString(" — " + p.Message)
		}
		b.WriteString("\n")
	}
	for _, s := range r.Settings {
		status := "已恢复"
		if s.Result != "ok" {
			status = "失败"
		}
		fmt.Fprintf(&b, "· 设置：%s %s（值：%s）", s.Label, status, s.Value)
		if s.Message != "" {
			b.WriteString(" — " + s.Message)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func formatSize(kb int64) string {
	const (
		mb = 1024
		gb = 1024 * mb
	)
	switch {
	case kb >= gb:
		return fmt.Sprintf("%.1f GB", float64(kb)/float64(gb))
	case kb >= mb:
		return fmt.Sprintf("%.1f MB", float64(kb)/float64(mb))
	default:
		return fmt.Sprintf("%d KB", kb)
	}
}
