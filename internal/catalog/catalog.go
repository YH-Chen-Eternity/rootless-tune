package catalog

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed data/telemetry.json data/ads.json
var dataFS embed.FS

const (
	CategoryTelemetry = "telemetry"
	CategoryAds       = "ads"
)

// Entry describes one system component that can be handled by the tool.
type Entry struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Category string   `json:"category,omitempty"`
	Vendors  []string `json:"vendors"`
	Carriers []string `json:"carriers,omitempty"`
	Package  string   `json:"package"`
	Verified bool     `json:"verified"`
	Requires string   `json:"requires,omitempty"`
	Note     string   `json:"note,omitempty"`
}

// Catalog is a versioned list of entries.
type Catalog struct {
	Schema  int     `json:"schema"`
	Name    string  `json:"name"`
	Source  string  `json:"source,omitempty"`
	Entries []Entry `json:"entries"`
}

func loadFile(path, category string) (Catalog, error) {
	raw, err := dataFS.ReadFile(path)
	if err != nil {
		return Catalog{}, err
	}
	var c Catalog
	if err := json.Unmarshal(raw, &c); err != nil {
		return Catalog{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if c.Schema != 1 {
		return Catalog{}, fmt.Errorf("%s: unsupported schema %d", path, c.Schema)
	}
	for i := range c.Entries {
		e := &c.Entries[i]
		e.Category = category
		if e.ID == "" || e.Name == "" || e.Package == "" || len(e.Vendors) == 0 {
			return Catalog{}, fmt.Errorf("%s: entry %d has missing required fields", path, i)
		}
		if e.Requires == "" {
			e.Requires = "adb"
		}
	}
	return c, nil
}

// Load returns the built-in telemetry and ads catalogs.
func Load() (telemetry Catalog, ads Catalog, err error) {
	if telemetry, err = loadFile("data/telemetry.json", CategoryTelemetry); err != nil {
		return Catalog{}, Catalog{}, err
	}
	if ads, err = loadFile("data/ads.json", CategoryAds); err != nil {
		return Catalog{}, Catalog{}, err
	}
	return telemetry, ads, nil
}

// VendorFamilies normalizes the reported brand/manufacturer into canonical
// vendor keys. Honor devices additionally match Huawei entries, because older
// Honor devices still ship Huawei components.
func VendorFamilies(brand, manufacturer string) []string {
	set := map[string]bool{}
	for _, v := range []string{brand, manufacturer} {
		v = strings.ToLower(strings.TrimSpace(v))
		if v == "" {
			continue
		}
		switch v {
		case "xiaomi", "redmi", "poco":
			set["xiaomi"] = true
		case "oppo", "oneplus", "realme":
			set["oppo"] = true
		case "vivo", "iqoo":
			set["vivo"] = true
		case "huawei":
			set["huawei"] = true
		case "honor":
			set["honor"] = true
			set["huawei"] = true
		case "meizu", "flyme":
			set["meizu"] = true
		case "motorola", "lenovo", "zui":
			set["motorola"] = true
		case "nubia", "redmagic", "red magic":
			set["nubia"] = true
		case "samsung":
			set["samsung"] = true
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	return out
}

// MatchVendor reports whether the entry applies to any of the given vendor
// families. "*" matches every device.
func (e Entry) MatchVendor(families []string) bool {
	for _, v := range e.Vendors {
		if v == "*" {
			return true
		}
		for _, f := range families {
			if strings.EqualFold(v, f) {
				return true
			}
		}
	}
	return false
}
