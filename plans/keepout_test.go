package plans

import (
	"errors"
	"testing"
)

func TestKeepoutVectors(t *testing.T) {
	// Cases from spec/keepout-vectors.json in millimetres: the plans run the
	// shared outline rules after converting units.
	cmPoly := func(pts ...[2]float64) []Point {
		out := make([]Point, len(pts))
		for i, p := range pts {
			out[i] = Point{X: p[0] * 10, Y: p[1] * 10}
		}
		return out
	}

	cases := []keepoutCase{
		{
			name:  "square holds every zone of the S-style body",
			body:  "st",
			poly:  cmPoly([2]float64{-60, -20}, [2]float64{-2, -20}, [2]float64{-2, 20}, [2]float64{-60, 20}),
			legal: true,
		},
		{
			name:     "dent cuts the pickups and bridge zone",
			body:     "st",
			poly:     cmPoly([2]float64{-60, -20}, [2]float64{-2, -20}, [2]float64{-2, 20}, [2]float64{-28, 0}, [2]float64{-60, 20}),
			legal:    false,
			wantErr:  ErrOutlineEntersHardware,
			wantCode: CodeOutlineEntersHardware,
			wantZone: "pickup-1",
		},
		{
			name:     "notch cuts the tone knob zone",
			body:     "st",
			poly:     cmPoly([2]float64{-60, -20}, [2]float64{-2, -20}, [2]float64{-2, 20}, [2]float64{-33, 9}, [2]float64{-60, 20}),
			legal:    false,
			wantErr:  ErrOutlineEntersHardware,
			wantCode: CodeOutlineEntersHardware,
			wantZone: "knob-2",
		},
		{
			name:     "notch cuts the switch zone",
			body:     "st",
			poly:     cmPoly([2]float64{-60, -20}, [2]float64{-2, -20}, [2]float64{-2, 20}, [2]float64{-28, 10}, [2]float64{-60, 20}),
			legal:    false,
			wantErr:  ErrOutlineEntersHardware,
			wantCode: CodeOutlineEntersHardware,
			wantZone: "switch",
		},
		{
			name:     "notch cuts the neck pocket",
			body:     "st",
			poly:     cmPoly([2]float64{-60, -20}, [2]float64{-2, -20}, [2]float64{-2, -3}, [2]float64{-12, -1}, [2]float64{-2, 1}, [2]float64{-2, 20}, [2]float64{-60, 20}),
			legal:    false,
			wantErr:  ErrOutlineEntersHardware,
			wantCode: CodeOutlineEntersHardware,
			wantZone: "neck-pocket",
		},
		{
			name:     "self-intersecting outline is refused",
			body:     "st",
			poly:     cmPoly([2]float64{-60, -20}, [2]float64{-2, 20}, [2]float64{-2, -20}, [2]float64{-60, 20}),
			legal:    false,
			wantErr:  ErrOutlineSelfIntersects,
			wantCode: CodeOutlineSelfIntersects,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkKeepoutCase(t, tc) })
	}
}

type keepoutCase struct {
	name     string
	body     string
	poly     []Point
	legal    bool
	wantErr  error
	wantCode string
	wantZone string
}

func checkKeepoutCase(t *testing.T, tc keepoutCase) {
	t.Helper()

	err := ValidateOutline(tc.poly, tc.body, nil)
	if tc.legal {
		if err != nil {
			t.Fatalf("expected legal outline, got %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !errors.Is(err, tc.wantErr) {
		t.Errorf("errors.Is(%v, %v) = false", err, tc.wantErr)
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T", err)
	}
	if ve.Code != tc.wantCode {
		t.Errorf("Code = %q, want %q", ve.Code, tc.wantCode)
	}
	if tc.wantZone != "" {
		cut := ViolatedKeepoutZones(tc.poly, tc.body, nil)
		found := false
		for _, id := range cut {
			if id == tc.wantZone {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("violated zones %v do not include %q", cut, tc.wantZone)
		}
	}
}

func TestBuiltinFactoryOutlinesHoldTheirKeepouts(t *testing.T) {
	for _, shape := range []string{"st", "te", "lp", "ex", "v"} {
		body, ok := defaultBodyOutline(shape)
		if !ok {
			t.Fatalf("missing default body outline for %s", shape)
		}
		if err := ValidateOutline(body.Outline, shape, nil); err != nil {
			t.Errorf("%s raw control outline failed keepouts: %v", shape, err)
		}
		flat, err := FlattenOutline(body.Outline, DefaultSplineSegmentsPerPoint)
		if err != nil {
			t.Fatalf("%s FlattenOutline failed: %v", shape, err)
		}
		if err := ValidateOutline(flat, shape, nil); err != nil {
			t.Errorf("%s flattened spline failed keepouts: %v", shape, err)
		}
	}
}
