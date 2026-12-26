package core

import (
	"context"

	"github.com/YH-Chen-Eternity/rootless-tune/internal/catalog"
)

// BuildPlan detects the device and resolves which catalog entries apply.
func BuildPlan(ctx context.Context, sh Shell, serial string, telemetryCat, adsCat catalog.Catalog) (Plan, error) {
	dev, err := DetectDevice(ctx, sh, serial)
	if err != nil {
		return Plan{}, err
	}
	states, err := ListPackageStates(ctx, sh)
	if err != nil {
		return Plan{}, err
	}
	brands := catalog.VendorFamilies(dev.Brand, dev.Manufacturer)
	plan := Plan{Device: dev, Brands: brands}
	build := func(c catalog.Catalog) []PackageTask {
		var tasks []PackageTask
		for _, e := range c.Entries {
			if !e.MatchVendor(brands) {
				continue
			}
			state, present := states[e.Package]
			if !present {
				continue
			}
			tasks = append(tasks, PackageTask{
				Entry:        e,
				State:        state,
				ActionNeeded: state == StateInstalled,
			})
		}
		return tasks
	}
	plan.Telemetry = build(telemetryCat)
	plan.Ads = build(adsCat)
	return plan, nil
}
