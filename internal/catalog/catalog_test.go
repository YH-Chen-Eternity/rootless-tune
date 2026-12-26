package catalog

import (
	"testing"
)

func TestLoadBuiltInCatalogs(t *testing.T) {
	tele, ads, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(tele.Entries) < 20 {
		t.Fatalf("telemetry entries = %d, want >= 20", len(tele.Entries))
	}
	if len(ads.Entries) != 4 {
		t.Fatalf("ads entries = %d, want 4", len(ads.Entries))
	}
	seen := map[string]bool{}
	for _, c := range []Catalog{tele, ads} {
		for _, e := range c.Entries {
			if seen[e.Package] {
				t.Errorf("duplicate package in catalogs: %s", e.Package)
			}
			seen[e.Package] = true
			if e.Category == "" {
				t.Errorf("entry %s has no category", e.ID)
			}
		}
	}
}

func TestVendorFamilies(t *testing.T) {
	cases := []struct {
		brand, manufacturer string
		want                []string
	}{
		{"Redmi", "Xiaomi", []string{"xiaomi"}},
		{"Xiaomi", "", []string{"xiaomi"}},
		{"POCO", "Xiaomi", []string{"xiaomi"}},
		{"OnePlus", "OnePlus", []string{"oppo"}},
		{"realme", "", []string{"oppo"}},
		{"iQOO", "vivo", []string{"vivo"}},
		{"HONOR", "HONOR", []string{"honor", "huawei"}},
		{"HUAWEI", "HUAWEI", []string{"huawei"}},
		{"motorola", "motorola", []string{"motorola"}},
		{"nubia", "", []string{"nubia"}},
	}
	for _, tc := range cases {
		got := VendorFamilies(tc.brand, tc.manufacturer)
		set := map[string]bool{}
		for _, g := range got {
			set[g] = true
		}
		for _, w := range tc.want {
			if !set[w] {
				t.Errorf("VendorFamilies(%q,%q) = %v, missing %q", tc.brand, tc.manufacturer, got, w)
			}
		}
	}
}

func TestMatchVendor(t *testing.T) {
	any := Entry{Vendors: []string{"*"}}
	if !any.MatchVendor(nil) {
		t.Error("wildcard entry should match unknown devices")
	}
	xiaomi := Entry{Vendors: []string{"xiaomi"}}
	if xiaomi.MatchVendor([]string{"oppo"}) {
		t.Error("xiaomi entry should not match oppo")
	}
	if !xiaomi.MatchVendor([]string{"xiaomi", "redmi"}) {
		t.Error("xiaomi entry should match xiaomi family")
	}
}
