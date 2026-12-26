// fake-adb simulates an Android device over the `adb` CLI for the Windows
// sandbox verification of RootlessTune. It persists state in a JSON file so
// the verification script can inspect what the app changed.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type State struct {
	Installed     []string          `json:"installed"`
	Retained      []string          `json:"retained"`
	Disabled      []string          `json:"disabled"`
	Settings      map[string]string `json:"settings"`
	DFAvailableKB int64             `json:"dfAvailableKB"`
}

var verifyDir = func() string {
	if d := os.Getenv("FAKE_ADB_DIR"); d != "" {
		return d
	}
	return `C:\RootlessTuneVerify`
}()

func statePath() string { return filepath.Join(verifyDir, "state.json") }
func logPath() string   { return filepath.Join(verifyDir, "adb.log") }

func logLine(line string) {
	_ = os.MkdirAll(verifyDir, 0o755)
	f, err := os.OpenFile(logPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s\t%s\n", time.Now().Format("2006-01-02 15:04:05"), line)
}

func initialState() State {
	installed := []string{
		"com.miui.analytics",
		"com.mobiletools.systemhelper",
		"com.xiaomi.registration",
		"com.miui.systemAdSolution",
		"com.mfashiongallery.emag",
		"com.oppo.ctautoregist",
		"com.miui.powerkeeper",
		"com.tencent.mm",
	}
	retained := append([]string{}, installed...)
	retained = append(retained, "com.miui.newhome")
	return State{
		Installed: installed,
		Retained:  retained,
		Disabled:  []string{},
		Settings: map[string]string{
			"secure/upload_log_pref":            "1",
			"global/send_action_app_error":      "1",
			"global/window_animation_scale":     "1.0",
			"global/transition_animation_scale": "1.0",
			"global/animator_duration_scale":    "1.0",
			"global/wifi_scan_always_enabled":   "1",
		},
		DFAvailableKB: 42 * 1024 * 1024,
	}
}

func loadState() State {
	raw, err := os.ReadFile(statePath())
	if err != nil {
		s := initialState()
		saveState(s)
		return s
	}
	var s State
	if err := json.Unmarshal(raw, &s); err != nil {
		s = initialState()
		saveState(s)
	}
	if s.Settings == nil {
		s.Settings = map[string]string{}
	}
	return s
}

func saveState(s State) {
	_ = os.MkdirAll(verifyDir, 0o755)
	raw, _ := json.MarshalIndent(s, "", "  ")
	_ = os.WriteFile(statePath(), raw, 0o644)
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
func add(list []string, v string) []string {
	if contains(list, v) {
		return list
	}
	return append(list, v)
}
func remove(list []string, v string) []string {
	out := list[:0]
	for _, x := range list {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}

func packageOutput(pkgs []string) string {
	sort.Strings(pkgs)
	var b strings.Builder
	for _, p := range pkgs {
		b.WriteString("package:" + p + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func props(key string) string {
	m := map[string]string{
		"ro.product.brand":         "Redmi",
		"ro.product.manufacturer":  "Xiaomi",
		"ro.product.model":         "22127RK46C",
		"ro.product.device":        "socrates",
		"ro.build.version.release": "16",
		"ro.build.version.sdk":     "36",
		"ro.miui.ui.version.name":  "V816",
	}
	return m[key]
}

func handleShell(s *State, cmd string) (string, error) {
	switch {
	case strings.HasPrefix(cmd, "getprop "):
		return props(strings.TrimPrefix(cmd, "getprop ")), nil
	case cmd == "cmd package list packages --user 0":
		return packageOutput(append([]string{}, s.Installed...)), nil
	case cmd == "cmd package list packages -u --user 0":
		all := append([]string{}, s.Retained...)
		for _, p := range s.Installed {
			all = add(all, p)
		}
		return packageOutput(all), nil
	case cmd == "cmd package list packages -d --user 0":
		var dis []string
		for _, p := range s.Disabled {
			if contains(s.Installed, p) {
				dis = append(dis, p)
			}
		}
		return packageOutput(dis), nil
	case strings.HasPrefix(cmd, "pm uninstall --user 0 "):
		pkg := strings.TrimPrefix(cmd, "pm uninstall --user 0 ")
		if pkg == "com.mfashiongallery.emag" {
			return "Failure [DELETE_FAILED_INTERNAL_ERROR]", nil
		}
		s.Installed = remove(s.Installed, pkg)
		s.Disabled = remove(s.Disabled, pkg)
		saveState(*s)
		return "Success", nil
	case strings.HasPrefix(cmd, "pm disable-user --user 0 "):
		pkg := strings.TrimPrefix(cmd, "pm disable-user --user 0 ")
		if !contains(s.Installed, pkg) {
			return "Failure [not installed]", nil
		}
		s.Disabled = add(s.Disabled, pkg)
		saveState(*s)
		return "Package " + pkg + " new state: disabled-user", nil
	case strings.HasPrefix(cmd, "pm enable --user 0 "):
		pkg := strings.TrimPrefix(cmd, "pm enable --user 0 ")
		s.Disabled = remove(s.Disabled, pkg)
		saveState(*s)
		return "Package " + pkg + " new state: enabled", nil
	case strings.HasPrefix(cmd, "cmd package install-existing --user 0 "):
		pkg := strings.TrimPrefix(cmd, "cmd package install-existing --user 0 ")
		if !contains(s.Retained, pkg) {
			return "Failure [INSTALL_FAILED_INVALID_APK]", nil
		}
		s.Installed = add(s.Installed, pkg)
		s.Disabled = remove(s.Disabled, pkg)
		saveState(*s)
		return "Package " + pkg + " installed for user: 0", nil
	case strings.HasPrefix(cmd, "settings get "):
		fields := strings.Fields(cmd)
		if len(fields) < 4 {
			return "", fmt.Errorf("bad settings get")
		}
		if v, ok := s.Settings[fields[2]+"/"+fields[3]]; ok {
			return v, nil
		}
		return "null", nil
	case strings.HasPrefix(cmd, "settings put "):
		fields := strings.Fields(cmd)
		if len(fields) < 5 {
			return "", fmt.Errorf("bad settings put")
		}
		s.Settings[fields[2]+"/"+fields[3]] = fields[4]
		saveState(*s)
		return "", nil
	case strings.HasPrefix(cmd, "settings delete "):
		fields := strings.Fields(cmd)
		if len(fields) >= 4 {
			delete(s.Settings, fields[2]+"/"+fields[3])
		}
		saveState(*s)
		return "Deleted 1 rows", nil
	case cmd == "df -k /data":
		total := int64(224 * 1024 * 1024)
		used := total - s.DFAvailableKB
		return fmt.Sprintf("Filesystem 1K-blocks Used Available Use%% Mounted on\n/dev/block/dm-57 %d %d %d 77%% /data", total, used, s.DFAvailableKB), nil
	case strings.HasPrefix(cmd, "cmd package trim-caches "):
		s.DFAvailableKB += 10 * 1024 * 1024
		saveState(*s)
		return "", nil
	case cmd == "cmd package bg-dexopt-job":
		time.Sleep(2 * time.Second)
		return "Job running...  To cancel it, run 'pm bg-dexopt-job --cancel'. in a separate shell.\nJob finished. See logs for details", nil
	default:
		return "", fmt.Errorf("fake adb does not implement: %s", cmd)
	}
}

func main() {
	args := os.Args[1:]
	line := strings.Join(args, " ")
	logLine("CALL " + line)
	if len(args) >= 1 && args[0] == "devices" {
		fmt.Println("List of devices attached")
		fmt.Println("FAKE123\tdevice product:socrates model:22127RK46C device:socrates transport_id:1")
		return
	}
	shellIdx := -1
	for i, a := range args {
		if a == "shell" {
			shellIdx = i
			break
		}
	}
	if shellIdx < 0 {
		fmt.Fprintln(os.Stderr, "fake adb: unsupported invocation: "+line)
		os.Exit(1)
	}
	cmd := strings.Join(args[shellIdx+1:], " ")
	s := loadState()
	out, err := handleShell(&s, cmd)
	if err != nil {
		logLine("ERR " + cmd + " :: " + err.Error())
		fmt.Fprintln(os.Stderr, "Error: "+err.Error())
		os.Exit(1)
	}
	logLine("OUT " + cmd + " :: " + strings.ReplaceAll(out, "\n", "\\n"))
	if out != "" {
		fmt.Println(out)
	}
}
