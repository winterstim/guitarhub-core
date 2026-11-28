package plans

import (
	"fmt"
	"math"
)

const (
	// MMPerInch is the exact international inch in millimetres.
	MMPerInch = 25.4
	// DefaultBoardOverhangMM is the default fretboard extension past the last fret.
	DefaultBoardOverhangMM = 8.0
	// MaxCumulativeFretErrorMM is the maximum allowed cumulative slot drift
	// from the nut datum (±0.13 mm / ±0.005").
	MaxCumulativeFretErrorMM = 0.13
)

// ScaleSpec defines single-scale or multiscale string lengths in millimetres.
// For a single scale, set LengthMM (or set BassMM and TrebleMM equally).
// For multiscale (fanned frets), set BassMM > TrebleMM > 0 and PerpendicularFret
// (e.g. 7, 8, or 9; 0 means the nut is perpendicular).
type ScaleSpec struct {
	LengthMM          float64 `json:"lengthMM,omitempty"`
	BassMM            float64 `json:"bassMM,omitempty"`
	TrebleMM          float64 `json:"trebleMM,omitempty"`
	PerpendicularFret float64 `json:"perpendicularFret,omitempty"`
}

// EffectiveBassMM returns the bass-side scale length in millimetres.
func (s ScaleSpec) EffectiveBassMM() float64 {
	if s.BassMM > 0 {
		return s.BassMM
	}
	return s.LengthMM
}

// EffectiveTrebleMM returns the treble-side scale length in millimetres.
func (s ScaleSpec) EffectiveTrebleMM() float64 {
	if s.TrebleMM > 0 {
		return s.TrebleMM
	}
	return s.LengthMM
}

// CenterScaleMM returns the centerline scale length (average of bass and treble).
func (s ScaleSpec) CenterScaleMM() float64 {
	return (s.EffectiveBassMM() + s.EffectiveTrebleMM()) / 2
}

// IsMultiscale reports whether bass and treble scales differ.
func (s ScaleSpec) IsMultiscale() bool {
	return math.Abs(s.EffectiveBassMM()-s.EffectiveTrebleMM()) > 1e-6
}

// Validate checks that the scale lengths and perpendicular fret are in range.
func (s ScaleSpec) Validate(fretCount int) error {
	lb := s.EffectiveBassMM()
	lt := s.EffectiveTrebleMM()
	if math.IsNaN(lb) || math.IsInf(lb, 0) || lb < 300 || lb > 1000 {
		return &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("fretboard bass scale length %.2f mm is outside the 300.00..1000.00 mm limit; set Scale.BassMM or Scale.LengthMM within 300..1000 mm.", lb),
			Err:  ErrInvalidSpec,
		}
	}
	if math.IsNaN(lt) || math.IsInf(lt, 0) || lt < 300 || lt > 1000 {
		return &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("fretboard treble scale length %.2f mm is outside the 300.00..1000.00 mm limit; set Scale.TrebleMM or Scale.LengthMM within 300..1000 mm.", lt),
			Err:  ErrInvalidSpec,
		}
	}
	if math.IsNaN(s.PerpendicularFret) || math.IsInf(s.PerpendicularFret, 0) ||
		s.PerpendicularFret < 0 || s.PerpendicularFret > float64(fretCount) {
		return &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("fretboard perpendicular fret %.1f frets is outside the 0..%d frets limit; set PerpendicularFret within 0..%d frets.", s.PerpendicularFret, fretCount, fretCount),
			Err:  ErrInvalidSpec,
		}
	}
	return nil
}

// FretSlot describes a single fret slot on the fretboard in plan coordinates.
type FretSlot struct {
	Number              int     `json:"number"`
	BassDistFromNutMM   float64 `json:"bassDistFromNutMM"`
	TrebleDistFromNutMM float64 `json:"trebleDistFromNutMM"`
	Bass                Point   `json:"bass"`
	Treble              Point   `json:"treble"`
	AngleDeg            float64 `json:"angleDeg"`
}

// FretboardLayout holds the computed nut, bridge saddle line, board outline,
// and all fret slot endpoints in plan coordinates (mm).
type FretboardLayout struct {
	NutBass           Point      `json:"nutBass"`
	NutTreble         Point      `json:"nutTreble"`
	BridgeBass        Point      `json:"bridgeBass"`
	BridgeTreble      Point      `json:"bridgeTreble"`
	Outline           []Point    `json:"outline"`
	Slots             []FretSlot `json:"slots"`
	ScaleBassMM       float64    `json:"scaleBassMM"`
	ScaleTrebleMM     float64    `json:"scaleTrebleMM"`
	PerpendicularFret float64    `json:"perpendicularFret"`
}

// FretPosition returns the distance in millimetres from the nut to fret n
// using the 12-tone equal temperament formula:
//
//	d_n = L - L / 2^(n/12)
func FretPosition(scaleMM float64, fret int) float64 {
	if fret <= 0 {
		return 0
	}
	return scaleMM - scaleMM/math.Pow(2, float64(fret)/12.0)
}

// FretPositionFrac returns the distance from the nut for any fractional fret
// position f (used to locate the perpendicular fret in multiscale layouts).
func FretPositionFrac(scaleMM, fret float64) float64 {
	if fret <= 0 {
		return 0
	}
	return scaleMM - scaleMM/math.Pow(2, fret/12.0)
}

// FretPositions returns the nut-to-fret distances in mm for frets 1..fretCount.
func FretPositions(scaleMM float64, fretCount int) ([]float64, error) {
	if math.IsNaN(scaleMM) || math.IsInf(scaleMM, 0) || scaleMM <= 0 {
		return nil, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("fretboard scale length %v mm is at or below the 0.00 mm minimum limit; set a positive scale length in mm.", scaleMM),
			Err:  ErrInvalidSpec,
		}
	}
	if fretCount < 1 {
		return nil, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("fretboard fret count %d frets is below the 1-fret minimum limit; set at least 1 fret.", fretCount),
			Err:  ErrInvalidSpec,
		}
	}
	out := make([]float64, fretCount)
	for n := 1; n <= fretCount; n++ {
		out[n-1] = FretPosition(scaleMM, n)
	}
	return out, nil
}

// ValidateFretPositions verifies that every fret distance in measured (mm from
// the nut datum) stays within MaxCumulativeFretErrorMM (±0.13 mm / ±0.005") of
// the theoretical 12-TET position for scaleMM.
func ValidateFretPositions(scaleMM float64, measured []float64) error {
	for i, got := range measured {
		want := FretPosition(scaleMM, i+1)
		diff := math.Abs(got - want)
		if math.IsNaN(diff) || math.IsInf(diff, 0) || diff > MaxCumulativeFretErrorMM {
			return &ValidationError{
				Code:    CodeFretToleranceDrift,
				Layer:   LayerFretSlots,
				Element: fmt.Sprintf("fret-%d", i+1),
				GapMM:   diff,
				Msg: fmt.Sprintf("fret-%d cumulative drift %.4f mm exceeds the +/-%.2f mm nut-datum limit; recompute 12-TET fret spacing.",
					i+1, diff, MaxCumulativeFretErrorMM),
				Err: ErrFretToleranceDrift,
			}
		}
	}
	return nil
}

// ComputeFretboard calculates the nut, bridge line, tapered fretboard outline,
// and all fret slot endpoints in plan coordinates (mm).
//
// bridgeCenterXMM is the X coordinate of the bridge saddle centerline.
// For single-scale guitars, nutX = bridgeCenterXMM + scaleMM and every fret is
// perpendicular to the centerline (AngleDeg == 0).
// For multiscale guitars, the perpendicular fret p sits perpendicular to the
// centerline at xp = bridgeCenterXMM + centerScale - centerDist(p), and the
// bass and treble fret lines fan around it.
func ComputeFretboard(scale ScaleSpec, fretCount int, bridgeCenterXMM, nutWidthMM, endWidthMM, overhangMM float64) (FretboardLayout, error) {
	if fretCount < 12 || fretCount > 36 {
		return FretboardLayout{}, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("fretboard fret count %d frets is outside the 12..36 frets limit; set FretCount within 12..36 frets.", fretCount),
			Err:  ErrInvalidSpec,
		}
	}
	if err := scale.Validate(fretCount); err != nil {
		return FretboardLayout{}, err
	}
	if math.IsNaN(bridgeCenterXMM) || math.IsInf(bridgeCenterXMM, 0) {
		return FretboardLayout{}, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("bridge saddle X (%v mm) is outside finite bounds; supply a finite X coordinate in mm.", bridgeCenterXMM),
			Err:  ErrInvalidSpec,
		}
	}
	if nutWidthMM <= 0 || endWidthMM < nutWidthMM {
		return FretboardLayout{}, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("fretboard nut width %.2f mm and end width %.2f mm violate the 0 < nut <= end mm limit; set positive widening widths.", nutWidthMM, endWidthMM),
			Err:  ErrInvalidSpec,
		}
	}
	if overhangMM <= 0 {
		overhangMM = DefaultBoardOverhangMM
	}

	lb := scale.EffectiveBassMM()
	lt := scale.EffectiveTrebleMM()
	lc := (lb + lt) / 2
	p := scale.PerpendicularFret

	dbP := FretPositionFrac(lb, p)
	dtP := FretPositionFrac(lt, p)
	dcP := (dbP + dtP) / 2

	xp := bridgeCenterXMM + lc - dcP
	xBass := func(d float64) float64 { return xp + dbP - d }
	xTreble := func(d float64) float64 { return xp + dtP - d }

	nutBassX := xBass(0)
	nutTrebleX := xTreble(0)
	nutCenterX := (nutBassX + nutTrebleX) / 2

	bridgeBassX := xBass(lb)
	bridgeTrebleX := xTreble(lt)

	lastBassD := FretPosition(lb, fretCount)
	lastTrebleD := FretPosition(lt, fretCount)
	endBassX := xBass(lastBassD) - overhangMM
	endTrebleX := xTreble(lastTrebleD) - overhangMM
	endCenterX := (endBassX + endTrebleX) / 2

	boardCenterLen := nutCenterX - endCenterX

	slots := make([]FretSlot, fretCount)
	for n := 1; n <= fretCount; n++ {
		db := FretPosition(lb, n)
		dt := FretPosition(lt, n)
		xb := xBass(db)
		xt := xTreble(dt)
		xc := (xb + xt) / 2

		t := (nutCenterX - xc) / boardCenterLen
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
		halfW := (nutWidthMM + (endWidthMM-nutWidthMM)*t) / 2
		angleDeg := math.Atan2(xb-xt, 2*halfW) * 180 / math.Pi

		slots[n-1] = FretSlot{
			Number:              n,
			BassDistFromNutMM:   db,
			TrebleDistFromNutMM: dt,
			Bass:                Point{X: xb, Y: -halfW},
			Treble:              Point{X: xt, Y: halfW},
			AngleDeg:            angleDeg,
		}
	}

	return FretboardLayout{
		NutBass:      Point{X: nutBassX, Y: -nutWidthMM / 2},
		NutTreble:    Point{X: nutTrebleX, Y: nutWidthMM / 2},
		BridgeBass:   Point{X: bridgeBassX, Y: -nutWidthMM / 2},
		BridgeTreble: Point{X: bridgeTrebleX, Y: nutWidthMM / 2},
		Outline: []Point{
			{X: nutBassX, Y: -nutWidthMM / 2},
			{X: nutTrebleX, Y: nutWidthMM / 2},
			{X: endTrebleX, Y: endWidthMM / 2},
			{X: endBassX, Y: -endWidthMM / 2},
		},
		Slots:             slots,
		ScaleBassMM:       lb,
		ScaleTrebleMM:     lt,
		PerpendicularFret: p,
	}, nil
}
