package core

import (
	"context"

	"github.com/YH-Chen-Eternity/rootless-tune/internal/catalog"
)

// Shell executes one adb shell command. It is implemented by adb.Client and
// by fakes in tests.
type Shell interface {
	Shell(ctx context.Context, command string) (string, error)
}

const (
	StateInstalled           = "installed"
	StateDisabled            = "disabled"
	StateUninstalledRetained = "uninstalled-retained"
	StateAbsent              = "absent"
)

// ProgressFunc receives a 0..100 percentage and a short Chinese status line.
type ProgressFunc func(percent int, message string)

type Device struct {
	Serial       string `json:"serial"`
	Brand        string `json:"brand"`
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	Codename     string `json:"codename"`
	Release      string `json:"release"`
	SDK          string `json:"sdk"`
	ROMName      string `json:"romName,omitempty"`
	Build        string `json:"build,omitempty"`
}

type PackageTask struct {
	Entry        catalog.Entry `json:"entry"`
	State        string        `json:"state"`
	ActionNeeded bool          `json:"actionNeeded"`
}

type Plan struct {
	Device    Device        `json:"device"`
	Brands    []string      `json:"brands"`
	Telemetry []PackageTask `json:"telemetry"`
	Ads       []PackageTask `json:"ads"`
}

type SettingSpec struct {
	Namespace string
	Key       string
	Value     string
	Label     string
}

type Options struct {
	Telemetry   bool
	Ads         bool
	Performance bool
	// Dexopt runs ART compilation (cmd package bg-dexopt-job). It is an
	// independent, opt-in option because it can take several minutes.
	Dexopt bool
}

type PackageChange struct {
	Package     string `json:"package"`
	Name        string `json:"name"`
	EntryID     string `json:"entryId"`
	Category    string `json:"category"`
	Requires    string `json:"requires,omitempty"`
	Verified    bool   `json:"verified"`
	PrevState   string `json:"prevState"`
	ActionTaken string `json:"actionTaken"`
	ResultState string `json:"resultState,omitempty"`
	Message     string `json:"message,omitempty"`
}

type SettingChange struct {
	Namespace string `json:"namespace"`
	Key       string `json:"key"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	Prev      string `json:"prev"`
	Existed   bool   `json:"existed"`
	Result    string `json:"result,omitempty"`
	Message   string `json:"message,omitempty"`
}

type Snapshot struct {
	ID            string          `json:"id"`
	Version       int             `json:"version"`
	CreatedAt     string          `json:"createdAt"`
	Device        Device          `json:"device"`
	Packages      []PackageChange `json:"packages"`
	Settings      []SettingChange `json:"settings"`
	CacheFreedKB  int64           `json:"cacheFreedKB"`
	CacheNote     string          `json:"cacheNote,omitempty"`
	DexoptRan     bool            `json:"dexoptRan"`
	DexoptMessage string          `json:"dexoptMessage,omitempty"`
	Completed     bool            `json:"completed"`
}

type RestorePackageResult struct {
	Package string `json:"package"`
	Name    string `json:"name"`
	Target  string `json:"target"`
	Result  string `json:"result"`
	Message string `json:"message,omitempty"`
}

type RestoreSettingResult struct {
	Namespace string `json:"namespace"`
	Key       string `json:"key"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	Result    string `json:"result"`
	Message   string `json:"message,omitempty"`
}

type RestoreReport struct {
	Packages []RestorePackageResult `json:"packages"`
	Settings []RestoreSettingResult `json:"settings"`
}
