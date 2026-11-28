package plans_test

import (
	"math"
	"testing"

	plans "github.com/winterstim/guitarhub-core/plans"
)

func TestStylePresetsAndOverrides(t *testing.T) {
	styles := []string{"s", "st", "t", "te", "single-cut", "lp", "sg", "superstrat", "offset"}
	for _, st := range styles {
		p, ok := plans.PresetForStyle(st)
		if !ok {
			t.Fatalf("PresetForStyle(%q) = false", st)
		}
		if p.BodyThicknessMM <= 0 || p.ScaleMM <= 0 || p.NeckPocketWidthMM <= 0 {
			t.Errorf("PresetForStyle(%q) has missing core defaults: %+v", st, p)
		}
	}
}

func TestPresetCase1(t *testing.T) {
	// SG preset defaults to 35 mm thin slab, TOM bridge, rear control cavity, 2.5 deg neck angle.
	sg := plans.ApplyStylePreset(plans.Spec{
		Name:  "SG Preset Check",
		Style: "sg",
		Body:  plans.BodySpec{Shape: "custom"},
	})
	if math.Abs(sg.Body.ThicknessMM-35.0) > 1e-9 {
		t.Errorf("SG ThicknessMM = %v, want 35.0", sg.Body.ThicknessMM)
	}
	if sg.Bridge.Type != "tune-o-matic" || sg.ControlCavity.Access != "rear" || sg.Neck.Pocket.AngleDeg != 2.5 {
		t.Errorf("unexpected SG preset fields: bridge=%s access=%s angle=%v",
			sg.Bridge.Type, sg.ControlCavity.Access, sg.Neck.Pocket.AngleDeg)
	}
}

func TestPresetCase2(t *testing.T) {
	// Superstrat 7-string widens neck pocket to 67 mm and sets recessed Floyd Rose.
	ss7 := plans.ApplyStylePreset(plans.Spec{
		Name:    "Superstrat 7",
		Style:   "superstrat",
		Strings: 7,
	})
	if ss7.Neck.Pocket.WidthMM != 67.0 {
		t.Errorf("7-string superstrat pocket width = %v, want 67.0", ss7.Neck.Pocket.WidthMM)
	}
	if ss7.Bridge.Type != "floyd_rose_recessed" || ss7.Bridge.TremBlockLengthMM != 37.0 {
		t.Errorf("unexpected superstrat bridge: %+v", ss7.Bridge)
	}
}

func TestPresetCase3(t *testing.T) {
	// Explicit spec fields override preset defaults.
	custom := plans.ApplyStylePreset(plans.Spec{
		Name:  "Custom S Override",
		Style: "s",
		Body:  plans.BodySpec{ThicknessMM: 42.0},
		Neck:  plans.NeckSpec{Scale: plans.ScaleSpec{LengthMM: 635.0}},
		ControlCavity: plans.ControlCavitySpec{
			Access:  "rear",
			DepthMM: 36.0,
		},
	})
	if custom.Body.ThicknessMM != 42.0 || custom.Neck.Scale.LengthMM != 635.0 || custom.ControlCavity.Access != "rear" {
		t.Errorf("preset overwrote explicit overrides: %+v", custom)
	}
}
