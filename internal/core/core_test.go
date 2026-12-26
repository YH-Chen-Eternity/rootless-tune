package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/YH-Chen-Eternity/rootless-tune/internal/catalog"
)

type fakeDevice struct {
	props          map[string]string
	installed      map[string]bool
	retained       map[string]bool
	disabled       map[string]bool
	settings       map[string]string
	blockUninstall map[string]bool
	blockDisable   map[string]bool
	dfAvailableKB  int64
	commands       []string
}

func newFakeXiaomi() *fakeDevice {
	f := &fakeDevice{
		props: map[string]string{
			"ro.product.brand":         "Redmi",
			"ro.product.manufacturer":  "Xiaomi",
			"ro.product.model":         "22127RK46C",
			"ro.product.device":        "socrates",
			"ro.build.version.release": "16",
			"ro.build.version.sdk":     "36",
			"ro.miui.ui.version.name":  "V816",
		},
		installed:      map[string]bool{},
		retained:       map[string]bool{},
		disabled:       map[string]bool{},
		settings:       map[string]string{},
		blockUninstall: map[string]bool{},
		blockDisable:   map[string]bool{},
		dfAvailableKB:  42 * 1024 * 1024,
	}
	for _, p := range []string{
		"com.miui.analytics",
		"com.mobiletools.systemhelper",
		"com.miui.systemAdSolution",
		"com.mfashiongallery.emag",
		"com.miui.powerkeeper",
		"com.oppo.ctautoregist",
		"com.qualcomm.qti.services.systemhelper",
	} {
		f.installed[p] = true
		f.retained[p] = true
	}
	f.settings = map[string]string{
		"secure/upload_log_pref":            "1",
		"global/send_action_app_error":      "1",
		"global/window_animation_scale":     "1.0",
		"global/transition_animation_scale": "1.0",
		"global/animator_duration_scale":    "1.0",
		"global/wifi_scan_always_enabled":   "1",
	}
	return f
}

func (f *fakeDevice) Shell(ctx context.Context, cmd string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	f.commands = append(f.commands, cmd)
	switch {
	case strings.HasPrefix(cmd, "getprop "):
		return f.props[strings.TrimPrefix(cmd, "getprop ")], nil
	case cmd == "cmd package list packages --user 0":
		return "package:" + strings.Join(sortedKeys(f.installed), "\npackage:"), nil
	case cmd == "cmd package list packages -u --user 0":
		all := map[string]bool{}
		for p := range f.retained {
			all[p] = true
		}
		for p := range f.installed {
			all[p] = true
		}
		return "package:" + strings.Join(sortedKeys(all), "\npackage:"), nil
	case cmd == "cmd package list packages -d --user 0":
		return "package:" + strings.Join(sortedKeys(f.disabled), "\npackage:"), nil
	case strings.HasPrefix(cmd, "pm uninstall --user 0 "):
		pkg := strings.TrimPrefix(cmd, "pm uninstall --user 0 ")
		if f.blockUninstall[pkg] {
			return "Failure [DELETE_FAILED_INTERNAL_ERROR]", nil
		}
		delete(f.installed, pkg)
		delete(f.disabled, pkg)
		return "Success", nil
	case strings.HasPrefix(cmd, "pm disable-user --user 0 "):
		pkg := strings.TrimPrefix(cmd, "pm disable-user --user 0 ")
		if f.blockDisable[pkg] {
			return "Failure [not allowed]", nil
		}
		f.disabled[pkg] = true
		return "Package " + pkg + " new state: disabled-user", nil
	case strings.HasPrefix(cmd, "pm enable --user 0 "):
		pkg := strings.TrimPrefix(cmd, "pm enable --user 0 ")
		delete(f.disabled, pkg)
		return "Package " + pkg + " new state: enabled", nil
	case strings.HasPrefix(cmd, "cmd package install-existing --user 0 "):
		pkg := strings.TrimPrefix(cmd, "cmd package install-existing --user 0 ")
		if !f.retained[pkg] {
			return "Failure [INSTALL_FAILED_INVALID_APK]", nil
		}
		f.installed[pkg] = true
		return "Package " + pkg + " installed for user: 0", nil
	case strings.HasPrefix(cmd, "settings get "):
		fields := strings.Fields(cmd)
		if v, ok := f.settings[fields[2]+"/"+fields[3]]; ok {
			return v, nil
		}
		return "null", nil
	case strings.HasPrefix(cmd, "settings put "):
		fields := strings.Fields(cmd)
		f.settings[fields[2]+"/"+fields[3]] = fields[4]
		return "", nil
	case strings.HasPrefix(cmd, "settings delete "):
		fields := strings.Fields(cmd)
		delete(f.settings, fields[2]+"/"+fields[3])
		return "Deleted 1 rows", nil
	case cmd == "df -k /data":
		return fmt.Sprintf("Filesystem 1K-blocks Used Available Use%% Mounted on\n/dev/block/dm-57 %d %d %d 77%% /data",
			224*1024*1024, 224*1024*1024-f.dfAvailableKB, f.dfAvailableKB), nil
	case strings.HasPrefix(cmd, "cmd package trim-caches "):
		f.dfAvailableKB += 10 * 1024 * 1024
		return "", nil
	case cmd == "cmd package bg-dexopt-job":
		return "Job running...  To cancel it, run 'pm bg-dexopt-job --cancel'. in a separate shell.\nJob finished. See logs for details", nil
	default:
		return "", fmt.Errorf("unexpected command: %s", cmd)
	}
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func TestBuildPlan(t *testing.T) {
	tele, ads, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	f := newFakeXiaomi()
	plan, err := BuildPlan(context.Background(), f, "SERIAL", tele, ads)
	if err != nil {
		t.Fatalf("BuildPlan error: %v", err)
	}
	if plan.Device.Brand != "Redmi" || plan.Device.Codename != "socrates" {
		t.Fatalf("unexpected device: %+v", plan.Device)
	}
	telePkgs := map[string]bool{}
	for _, task := range plan.Telemetry {
		telePkgs[task.Entry.Package] = true
	}
	if !telePkgs["com.miui.analytics"] || !telePkgs["com.mobiletools.systemhelper"] {
		t.Fatalf("missing expected telemetry packages: %v", telePkgs)
	}
	if telePkgs["com.oppo.ctautoregist"] {
		t.Fatal("oppo package should not match a Xiaomi device")
	}
	adsPkgs := map[string]bool{}
	for _, task := range plan.Ads {
		adsPkgs[task.Entry.Package] = true
	}
	if !adsPkgs["com.miui.systemAdSolution"] || !adsPkgs["com.mfashiongallery.emag"] {
		t.Fatalf("missing expected ads packages: %v", adsPkgs)
	}
}

func TestOptimizeAndRestore(t *testing.T) {
	tele, ads, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	f := newFakeXiaomi()
	f.blockUninstall["com.mfashiongallery.emag"] = true // force disable fallback
	store := t.TempDir()
	var lastPct int
	var progressCalls int
	snap, err := Optimize(context.Background(), f, "SERIAL", tele, ads,
		Options{Telemetry: true, Ads: true, Performance: true, Dexopt: true}, store,
		func(pct int, msg string) {
			lastPct = pct
			progressCalls++
		})
	if err != nil {
		t.Fatalf("Optimize error: %v", err)
	}
	if !snap.Completed {
		t.Fatal("snapshot not completed")
	}
	if progressCalls == 0 || lastPct != 100 {
		t.Fatalf("progress not reported to 100 (calls=%d last=%d)", progressCalls, lastPct)
	}
	if len(snap.Packages) != 4 {
		t.Fatalf("packages = %d, want 4", len(snap.Packages))
	}
	actions := map[string]string{}
	for _, pc := range snap.Packages {
		actions[pc.Package] = pc.ActionTaken
		if pc.ResultState == "" {
			t.Errorf("package %s has no result state", pc.Package)
		}
	}
	if actions["com.miui.analytics"] != "uninstalled" ||
		actions["com.mobiletools.systemhelper"] != "uninstalled" ||
		actions["com.miui.systemAdSolution"] != "uninstalled" {
		t.Fatalf("unexpected actions: %v", actions)
	}
	if actions["com.mfashiongallery.emag"] != "disabled" {
		t.Fatalf("fashiongallery action = %q, want disabled", actions["com.mfashiongallery.emag"])
	}
	if f.installed["com.miui.analytics"] {
		t.Fatal("analytics should be uninstalled for user 0")
	}
	if !f.disabled["com.mfashiongallery.emag"] {
		t.Fatal("fashiongallery should be disabled")
	}
	if !f.installed["com.miui.powerkeeper"] || !f.installed["com.oppo.ctautoregist"] {
		t.Fatal("protected or unrelated packages must remain untouched")
	}
	if len(snap.Settings) != 6 {
		t.Fatalf("settings = %d, want 6", len(snap.Settings))
	}
	for _, sc := range snap.Settings {
		if sc.Result != "ok" {
			t.Errorf("setting %s/%s result = %q msg = %q", sc.Namespace, sc.Key, sc.Result, sc.Message)
		}
	}
	if got := f.settings["global/window_animation_scale"]; got != "0.5" {
		t.Errorf("window_animation_scale = %q, want 0.5", got)
	}
	if got := f.settings["global/wifi_scan_always_enabled"]; got != "0" {
		t.Errorf("wifi_scan_always_enabled = %q, want 0", got)
	}
	if got := f.settings["secure/upload_log_pref"]; got != "0" {
		t.Errorf("upload_log_pref = %q, want 0", got)
	}
	if snap.CacheFreedKB != 10*1024*1024 {
		t.Errorf("CacheFreedKB = %d, want 10GB", snap.CacheFreedKB)
	}
	if !snap.DexoptRan {
		t.Errorf("DexoptRan = false, msg=%q", snap.DexoptMessage)
	}
	if _, err := os.Stat(filepath.Join(store, "last-snapshot.json")); err != nil {
		t.Fatalf("last-snapshot.json missing: %v", err)
	}
	loaded, err := LoadLastSnapshot(store)
	if err != nil {
		t.Fatalf("LoadLastSnapshot error: %v", err)
	}
	if loaded.ID != snap.ID {
		t.Fatalf("loaded snapshot ID = %q, want %q", loaded.ID, snap.ID)
	}

	report, err := Restore(context.Background(), f, loaded, nil)
	if err != nil {
		t.Fatalf("Restore error: %v", err)
	}
	if len(report.Packages) != 4 {
		t.Fatalf("restored packages = %d, want 4", len(report.Packages))
	}
	for _, r := range report.Packages {
		if r.Result != "ok" {
			t.Errorf("restore %s failed: %s (%s)", r.Package, r.Result, r.Message)
		}
	}
	for _, r := range report.Settings {
		if r.Result != "ok" {
			t.Errorf("restore setting %s/%s failed: %s (%s)", r.Namespace, r.Key, r.Result, r.Message)
		}
	}
	for _, p := range []string{"com.miui.analytics", "com.mobiletools.systemhelper", "com.miui.systemAdSolution", "com.mfashiongallery.emag"} {
		if !f.installed[p] {
			t.Errorf("%s should be installed again", p)
		}
		if f.disabled[p] {
			t.Errorf("%s should be enabled again", p)
		}
	}
	for k, want := range map[string]string{
		"secure/upload_log_pref":            "1",
		"global/send_action_app_error":      "1",
		"global/window_animation_scale":     "1.0",
		"global/transition_animation_scale": "1.0",
		"global/animator_duration_scale":    "1.0",
		"global/wifi_scan_always_enabled":   "1",
	} {
		if got := f.settings[k]; got != want {
			t.Errorf("restored setting %s = %q, want %q", k, got, want)
		}
	}
}

func TestOptimizeProtectedAndUnsupported(t *testing.T) {
	f := newFakeXiaomi()
	f.installed["com.vivo.devicereg"] = true
	f.retained["com.vivo.devicereg"] = true
	f.blockUninstall["com.vivo.devicereg"] = true
	f.blockDisable["com.vivo.devicereg"] = true
	cat := catalog.Catalog{Schema: 1, Name: "test", Entries: []catalog.Entry{
		{ID: "protected", Name: "PowerKeeper", Category: catalog.CategoryAds, Vendors: []string{"*"},
			Package: "com.miui.powerkeeper", Requires: "adb"},
		{ID: "vivo-device", Name: "vivo Devicereg", Category: catalog.CategoryAds, Vendors: []string{"xiaomi"},
			Package: "com.vivo.devicereg", Requires: "dhizuku-or-root"},
	}}
	snap, err := Optimize(context.Background(), f, "SERIAL", catalog.Catalog{Schema: 1, Entries: []catalog.Entry{}}, cat,
		Options{Ads: true}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Optimize error: %v", err)
	}
	if len(snap.Packages) != 2 {
		t.Fatalf("packages = %d, want 2", len(snap.Packages))
	}
	byPkg := map[string]PackageChange{}
	for _, pc := range snap.Packages {
		byPkg[pc.Package] = pc
	}
	if byPkg["com.miui.powerkeeper"].ActionTaken != "skipped" {
		t.Fatalf("powerkeeper action = %q, want skipped", byPkg["com.miui.powerkeeper"].ActionTaken)
	}
	if byPkg["com.vivo.devicereg"].ActionTaken != "failed" {
		t.Fatalf("vivo devicereg action = %q, want failed", byPkg["com.vivo.devicereg"].ActionTaken)
	}
	if !strings.Contains(byPkg["com.vivo.devicereg"].Message, "Dhizuku") {
		t.Fatalf("vivo devicereg message missing Dhizuku hint: %q", byPkg["com.vivo.devicereg"].Message)
	}
	if !f.installed["com.miui.powerkeeper"] {
		t.Fatal("protected package was modified")
	}
}

func TestDexoptIsOptional(t *testing.T) {
	// Performance optimization alone must not run ART compilation.
	f := newFakeXiaomi()
	snap, err := Optimize(context.Background(), f, "SERIAL",
		catalog.Catalog{Schema: 1}, catalog.Catalog{Schema: 1},
		Options{Performance: true}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Optimize error: %v", err)
	}
	if snap.DexoptRan {
		t.Fatal("DexoptRan should be false when Dexopt option is not selected")
	}
	if snap.DexoptMessage != "" {
		t.Fatalf("DexoptMessage = %q, want empty", snap.DexoptMessage)
	}
	for _, cmd := range f.commands {
		if strings.Contains(cmd, "bg-dexopt-job") {
			t.Fatalf("bg-dexopt-job must not run without the Dexopt option: %q", cmd)
		}
	}
	if len(snap.Settings) != 4 {
		t.Fatalf("perf settings = %d, want 4", len(snap.Settings))
	}
	if snap.CacheFreedKB != 10*1024*1024 {
		t.Fatalf("CacheFreedKB = %d, want 10GB", snap.CacheFreedKB)
	}

	// Selecting only ART compilation runs dexopt without touching perf settings or cache.
	f2 := newFakeXiaomi()
	snap2, err := Optimize(context.Background(), f2, "SERIAL",
		catalog.Catalog{Schema: 1}, catalog.Catalog{Schema: 1},
		Options{Dexopt: true}, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Optimize (dexopt only) error: %v", err)
	}
	if !snap2.DexoptRan {
		t.Fatal("DexoptRan should be true when Dexopt option is selected")
	}
	if len(snap2.Settings) != 0 || snap2.CacheFreedKB != 0 {
		t.Fatalf("dexopt-only should not change settings/cache: settings=%d freed=%d", len(snap2.Settings), snap2.CacheFreedKB)
	}
	if got := f2.settings["global/window_animation_scale"]; got != "1.0" {
		t.Fatalf("window_animation_scale = %q, want untouched 1.0", got)
	}
	sawDex, sawTrim := false, false
	for _, cmd := range f2.commands {
		if strings.Contains(cmd, "bg-dexopt-job") {
			sawDex = true
		}
		if strings.Contains(cmd, "trim-caches") {
			sawTrim = true
		}
	}
	if !sawDex || sawTrim {
		t.Fatalf("dexopt-only commands: dex=%v trim=%v", sawDex, sawTrim)
	}
}

func TestRequiresAtLeastOneOption(t *testing.T) {
	f := newFakeXiaomi()
	if _, err := Optimize(context.Background(), f, "SERIAL", catalog.Catalog{}, catalog.Catalog{}, Options{}, "", nil); err == nil {
		t.Fatal("expected error when no option selected")
	}
}

func TestParseAvailableKB(t *testing.T) {
	out := "Filesystem      1K-blocks     Used Available Use% Mounted on\n/dev/block/dm-57 234881024 184000000  50881024  77% /data\n"
	got, ok := parseAvailableKB(out)
	if !ok || got != 50881024 {
		t.Fatalf("parseAvailableKB = %d,%v want 50881024,true", got, ok)
	}
}
