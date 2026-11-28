package plans_test

import (
	"errors"
	"testing"

	plans "github.com/winterstim/guitarhub-core/plans"
)

func baseCustomRectSpec() plans.Spec {
	return plans.Spec{
		Name:    "Standards Test Guitar",
		Strings: 6,
		Body: plans.BodySpec{
			Shape:       "custom",
			ThicknessMM: 45.0,
			OutlineMode: "polygon",
			Outline: []plans.Point{
				{-520, -180},
				{-50, -180},
				{-50, 180},
				{-520, 180},
			},
		},
		Neck: plans.NeckSpec{
			Scale:           plans.ScaleSpec{LengthMM: 647.7},
			FretCount:       22,
			NutWidthMM:      42.8,
			EndWidthMM:      56.5,
			FretSlotDepthMM: 2.0,
			Pocket: plans.NeckPocketSpec{
				Center:         plans.Point{X: -120, Y: 0},
				LengthMM:       76.0,
				WidthMM:        56.0,
				CornerRadiusMM: 6.0,
				DepthMM:        16.0,
				HeelShape:      "rounded",
			},
		},
		Bridge: plans.BridgeSpec{
			Type:            "hardtail",
			Center:          plans.Point{X: -350, Y: 0},
			LengthMM:        39.0,
			WidthMM:         73.0,
			StringSpacingMM: 52.5,
		},
		Pickups: []plans.PickupSpec{
			{
				Slot:           "bridge",
				Type:           "humbucker",
				MountType:      "direct",
				Center:         plans.Point{X: -295, Y: 0},
				LengthMM:       41.0,
				WidthMM:        81.0,
				CornerRadiusMM: 4.0,
				DepthMM:        22.0,
			},
		},
		ControlCavity: plans.ControlCavitySpec{
			Access:  "front",
			DepthMM: 35.0,
		},
		Knobs: []plans.KnobSpec{
			{Name: "volume", Center: plans.Point{X: -320, Y: 75}, HoleDiameterMM: 9.5},
			{Name: "tone", Center: plans.Point{X: -370, Y: 95}, HoleDiameterMM: 9.5},
		},
		Jack: &plans.JackSpec{Type: "face", Center: plans.Point{X: -430, Y: 110}, DiameterMM: 22.0},
	}
}

func TestStandardsHardErrors(t *testing.T) {
	cases := []struct {
		name     string
		mutate   func(*plans.Spec)
		wantErr  error
		wantCode string
	}{
		{
			name: "1_floyd_body_too_thin",
			mutate: func(s *plans.Spec) {
				s.Body.ThicknessMM = 38.0
				s.Bridge.Type = "floyd_rose_recessed"
				s.Bridge.TremBlockLengthMM = 37.0
			},
			wantErr:  plans.ErrFloydBodyTooThin,
			wantCode: plans.CodeFloydBodyTooThin,
		},
		{
			name: "2_overlapping_through_piercing",
			mutate: func(s *plans.Spec) {
				s.ControlCavity.Access = "rear"
				s.ControlCavity.DepthMM = 26.0
				s.ControlCavity.Polygon = []plans.Point{{-310, -20}, {-280, -20}, {-280, 20}, {-310, 20}}
			},
			wantErr:  plans.ErrRoutesTooClose,
			wantCode: plans.CodeRoutesTooClose,
		},
		{
			name: "3_pickup_too_shallow",
			mutate: func(s *plans.Spec) {
				s.Pickups[0].Type = "p90_stack"
				s.Pickups[0].DepthMM = 22.0 // requires 24.13 mm
			},
			wantErr:  plans.ErrPickupTooShallow,
			wantCode: plans.CodePickupTooShallow,
		},
		{
			name: "4_incompatible_neck_heel_and_pocket",
			mutate: func(s *plans.Spec) {
				s.Neck.HeelShape = "squared"
				s.Neck.Pocket.HeelShape = "rounded"
			},
			wantErr:  plans.ErrIncompatibleNeckHeel,
			wantCode: plans.CodeIncompatibleNeckHeel,
		},
		{
			name: "5_scale_length_mismatch",
			mutate: func(s *plans.Spec) {
				s.Neck.Scale.LengthMM = 609.6 // 24" neck on 25.5" body
				s.Neck.BodyScaleMM = 647.7
			},
			wantErr:  plans.ErrScaleMismatch,
			wantCode: plans.CodeScaleMismatch,
		},
		{
			name: "6_pickguard_bridge_p90_volume1_collision",
			mutate: func(s *plans.Spec) {
				s.Style = "s"
				s.Pickups[0].Type = "p90"
				s.Pickups[0].MountType = "pickguard"
			},
			wantErr:  plans.ErrPickguardP90VolCollision,
			wantCode: plans.CodePickguardP90VolCollision,
		},
		{
			name: "7_short_shaft_pot_in_rear_wood_cavity",
			mutate: func(s *plans.Spec) {
				s.ControlCavity.Access = "rear"
				s.ControlCavity.PotType = "short_shaft"
			},
			wantErr:  plans.ErrPotShaftTooShort,
			wantCode: plans.CodePotShaftTooShort,
		},
		{
			name: "8_missing_neck_angle_on_tune_o_matic",
			mutate: func(s *plans.Spec) {
				s.Bridge.Type = "tune-o-matic"
				s.Neck.Pocket.AngleDeg = 0
			},
			wantErr:  plans.ErrMissingNeckAngle,
			wantCode: plans.CodeMissingNeckAngle,
		},
		{
			name: "8b_missing_neck_angle_on_non_recessed_floyd",
			mutate: func(s *plans.Spec) {
				s.Bridge.Type = "floyd_rose_non_recessed"
				s.Neck.Pocket.AngleDeg = 0
			},
			wantErr:  plans.ErrMissingNeckAngle,
			wantCode: plans.CodeMissingNeckAngle,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := baseCustomRectSpec()
			tc.mutate(&spec)
			_, err := plans.Generate(spec, plans.Options{})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err = %v, want errors.Is(_, %v)", err, tc.wantErr)
			}
			var ve *plans.ValidationError
			if !errors.As(err, &ve) || ve.Code != tc.wantCode {
				t.Errorf("ValidationError = %+v, want Code=%q", ve, tc.wantCode)
			}
		})
	}

	// ValidateFretPositions rejects cumulative drift > 0.13 mm.
	frets, err := plans.FretPositions(647.7, 22)
	if err != nil {
		t.Fatal(err)
	}
	if err := plans.ValidateFretPositions(647.7, frets); err != nil {
		t.Fatalf("exact frets rejected: %v", err)
	}
	frets[11] += 0.20 // > 0.13 mm cumulative drift
	if err := plans.ValidateFretPositions(647.7, frets); !errors.Is(err, plans.ErrFretToleranceDrift) {
		t.Errorf("expected ErrFretToleranceDrift, got %v", err)
	}
}

func TestStandardsWarnings(t *testing.T) {
	// Spec triggering multiple warnings (including rules) must still SUCCEED (not hard-error).
	spec := baseCustomRectSpec()
	spec.Style = "s"
	spec.Body.ThicknessMM = 40.5
	spec.Body.BackRoundoverMM = 4.76
	spec.Bridge.Type = "floyd_rose_recessed"
	spec.Bridge.TremBlockLengthMM = 38.0 // 2.5 mm clearance (< 3.0 mm warning)
	spec.Pickups[0].DepthMM = 19.05      // leaves 40.5 - 19.05 - 16.0 = 5.45 mm >= 5.0 mm floor
	spec.Pickups[0].CornerRadiusMM = 2.5 // < 3.175 mm radius of 6.35 mm bit
	spec.Neck.HeelShape = "rounded"
	spec.Neck.Pocket.HeelShape = "squared"
	spec.Neck.FretSlotWidthMM = 0.58
	spec.Neck.FretTangWidthMM = 0.65
	spec.ControlCavity.Access = "rear"
	spec.ControlCavity.DepthMM = 30.5 // 10.0 mm ceiling >= 9.53 mm warning
	spec.ControlCavity.CoverMaterial = "wood"
	spec.ControlCavity.CoverThicknessMM = 2.5 // < 3.18 mm wooden cover warning
	spec.ControlCavity.RabbetDepthMM = 2.5    // lacks 0.79 mm finish allowance

	plan, err := plans.Generate(spec, plans.Options{BitDiameterMM: 6.35})
	if err != nil {
		t.Fatalf("warnings should allow export, got hard error: %v", err)
	}

	gotCodes := map[string]bool{}
	for _, w := range plan.Warnings {
		gotCodes[w.Code] = true
	}
	for _, want := range []string{
		"floyd_block_clearance",
		"rounded_heel_in_squared_pocket",
		"direct_mount_pickup",
		"corner_radius_vs_bit",
		"control_ceiling_thick_for_pot",
		"control_ceiling_band",
		"cover_plate_rabbet",
		"stud_spacing_variance",
		"fret_tang_oversize",
		"fretboard_overhang_gap",
		"trademark_advisory",
	} {
		if !gotCodes[want] {
			t.Errorf("missing expected warning %q (got %v)", want, plan.Warnings)
		}
	}
}

func TestBitDiameterConsistency(t *testing.T) {
	// Default Options.BitDiameterMM (6.35 mm -> 3.175 mm radius) fits 4.00 mm pickup corners with ZERO warnings.
	spec := baseCustomRectSpec()
	spec.Pickups[0].CornerRadiusMM = 4.0
	planDefault, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		t.Fatalf("Generate(default opts) failed: %v", err)
	}
	for _, w := range planDefault.Warnings {
		if w.Code == "corner_radius_vs_bit" {
			t.Errorf("unexpected corner_radius_vs_bit warning for 4.00 mm corner with default 6.35 mm bit: %+v", w)
		}
	}

	// Passing BitDiameterMM: 10.0 (5.00 mm radius) warns with 10.00 mm bit & 5.00 mm radius in message.
	plan10, err := plans.Generate(spec, plans.Options{BitDiameterMM: 10.0})
	if err != nil {
		t.Fatalf("Generate(10mm bit) failed: %v", err)
	}
	found10 := false
	for _, w := range plan10.Warnings {
		if w.Code == "corner_radius_vs_bit" {
			found10 = true
			if !containsAll(w.Msg, "4.00 mm", "5.00 mm", "10.00 mm") {
				t.Errorf("10mm bit warning missing expected sizes: %q", w.Msg)
			}
		}
	}
	if !found10 {
		t.Errorf("expected corner_radius_vs_bit warning when BitDiameterMM=10.0 and CornerRadiusMM=4.0")
	}

	// CornerRadiusMM: 2.5 with default 6.35 mm bit warns naming 6.35 mm bit and 3.175 mm radius.
	spec.Pickups[0].CornerRadiusMM = 2.5
	planSmall, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		t.Fatalf("Generate(2.5mm corner) failed: %v", err)
	}
	found635 := false
	for _, w := range planSmall.Warnings {
		if w.Code == "corner_radius_vs_bit" {
			found635 = true
			if !containsAll(w.Msg, "2.50 mm", "3.175 mm", "6.35 mm") {
				t.Errorf("default 6.35mm bit warning missing expected sizes: %q", w.Msg)
			}
		}
	}
	if !found635 {
		t.Errorf("expected corner_radius_vs_bit warning for 2.50 mm corner with default 6.35 mm bit")
	}
}

func TestTrademarkWarningText(t *testing.T) {
	const wantMsg = "Body outline is close to a well-known factory shape; check trademark and trade-dress rules before selling guitars built from it."

	for _, shape := range []string{"st", "te", "lp", "ex", "v"} {
		doc := `{"version":1,"body":{"shape":"` + shape + `"},"hardware":{"bridge":"fixed","pickups":["humbucker","none","humbucker"]}}`
		spec, err := plans.FromDocumentJSON([]byte(doc))
		if err != nil {
			t.Fatalf("%s FromDocumentJSON failed: %v", shape, err)
		}
		plan, err := plans.Generate(spec, plans.Options{})
		if err != nil {
			t.Fatalf("%s Generate failed: %v", shape, err)
		}

		count := 0
		for _, w := range plan.Warnings {
			if w.Code == "trademark_advisory" {
				count++
				if w.Msg != wantMsg {
					t.Errorf("%s trademark_advisory msg = %q, want %q", shape, w.Msg, wantMsg)
				}
			}
		}
		if count != 1 {
			t.Errorf("%s trademark_advisory count = %d, want 1", shape, count)
		}
	}

	custom := baseCustomRectSpec()
	customPlan, err := plans.Generate(custom, plans.Options{})
	if err != nil {
		t.Fatalf("custom Generate failed: %v", err)
	}
	for _, w := range customPlan.Warnings {
		if w.Code == "trademark_advisory" {
			t.Errorf("unexpected trademark_advisory on custom shape: %+v", w)
		}
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		found := false
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
