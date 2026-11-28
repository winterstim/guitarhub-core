package plans

import (
	"math"
	"testing"
)

func TestFretPositions_KnownTables(t *testing.T) {
	// Standard 25.5" (647.70 mm) and 24.75" (628.65 mm) 12-TET reference values
	// from Stewart-MacDonald / standard luthier fret calculators (mm).
	want255 := []float64{
		36.35, 70.66, 103.05, 133.62, 162.47, 189.71,
		215.41, 239.67, 262.58, 284.19, 304.59, 323.85,
		342.03, 359.18, 375.38, 390.66, 405.09, 418.70,
		431.56, 443.69, 455.14, 465.95, 476.15, 485.77,
	}
	want2475 := []float64{
		35.28, 68.59, 100.02, 129.69, 157.69, 184.13,
		209.08, 232.63, 254.85, 275.83, 295.63, 314.32,
		331.97, 348.62, 364.34, 379.17, 393.17, 406.39,
		418.86, 430.64, 441.75, 452.24, 462.14, 471.49,
	}

	check := func(name string, scaleMM float64, want []float64) {
		t.Helper()
		got, err := FretPositions(scaleMM, len(want))
		if err != nil {
			t.Fatalf("%s: FretPositions failed: %v", name, err)
		}
		for i := range want {
			if diff := math.Abs(got[i] - want[i]); diff > 0.01 {
				t.Errorf("%s fret %d: got %.4f mm, want %.2f mm (diff %.4f)", name, i+1, got[i], want[i], diff)
			}
		}
		// Exact octave invariants.
		if diff := math.Abs(got[11] - scaleMM/2); diff > 1e-9 {
			t.Errorf("%s 12th fret = %v, want %v", name, got[11], scaleMM/2)
		}
		if diff := math.Abs(got[23] - 3*scaleMM/4); diff > 1e-9 {
			t.Errorf("%s 24th fret = %v, want %v", name, got[23], 3*scaleMM/4)
		}
	}

	check(`25.5"`, 25.5*MMPerInch, want255)
	check(`24.75"`, 24.75*MMPerInch, want2475)
}

func TestComputeFretboard_SingleAndMultiscale(t *testing.T) {
	// Single scale 25.5".
	single, err := ComputeFretboard(ScaleSpec{LengthMM: 647.7}, 22, -342.7, 42.8, 56.5, 8.0)
	if err != nil {
		t.Fatalf("single scale failed: %v", err)
	}
	if len(single.Slots) != 22 {
		t.Fatalf("got %d slots, want 22", len(single.Slots))
	}
	for _, s := range single.Slots {
		if math.Abs(s.AngleDeg) > 1e-9 {
			t.Errorf("single scale fret %d has angle %v deg, want 0", s.Number, s.AngleDeg)
		}
	}
	if math.Abs(single.NutBass.X-305.0) > 1e-9 {
		t.Errorf("single scale nut X = %v, want 305.0", single.NutBass.X)
	}

	// Multiscale 25.5" - 27.0" with perpendicular fret 8.
	bassMM := 27.0 * MMPerInch   // 685.8 mm
	trebleMM := 25.5 * MMPerInch // 647.7 mm
	ms, err := ComputeFretboard(ScaleSpec{
		BassMM:            bassMM,
		TrebleMM:          trebleMM,
		PerpendicularFret: 8,
	}, 24, -350.0, 48.0, 66.0, 8.0)
	if err != nil {
		t.Fatalf("multiscale failed: %v", err)
	}

	// Exact bass and treble scale lengths between nut and bridge saddles.
	if got := ms.NutBass.X - ms.BridgeBass.X; math.Abs(got-bassMM) > 1e-9 {
		t.Errorf("bass scale span = %v, want %v", got, bassMM)
	}
	if got := ms.NutTreble.X - ms.BridgeTreble.X; math.Abs(got-trebleMM) > 1e-9 {
		t.Errorf("treble scale span = %v, want %v", got, trebleMM)
	}

	// Fret 8 is perpendicular (Bass.X == Treble.X, AngleDeg == 0).
	f8 := ms.Slots[7]
	if math.Abs(f8.Bass.X-f8.Treble.X) > 1e-9 || math.Abs(f8.AngleDeg) > 1e-9 {
		t.Errorf("fret 8 not perpendicular: bassX=%v trebleX=%v angle=%v", f8.Bass.X, f8.Treble.X, f8.AngleDeg)
	}

	// Nut fans toward headstock on bass side (NutBass.X > NutTreble.X).
	if ms.NutBass.X <= ms.NutTreble.X {
		t.Errorf("expected NutBass.X > NutTreble.X, got %v <= %v", ms.NutBass.X, ms.NutTreble.X)
	}
	// Bridge fans toward tail on bass side (BridgeBass.X < BridgeTreble.X).
	if ms.BridgeBass.X >= ms.BridgeTreble.X {
		t.Errorf("expected BridgeBass.X < BridgeTreble.X, got %v >= %v", ms.BridgeBass.X, ms.BridgeTreble.X)
	}
	// Frets below and above fret 8 lean in opposite directions.
	if ms.Slots[0].AngleDeg <= 0 || ms.Slots[23].AngleDeg >= 0 {
		t.Errorf("expected opposite fan angles around fret 8, got f1=%v f24=%v", ms.Slots[0].AngleDeg, ms.Slots[23].AngleDeg)
	}
}
