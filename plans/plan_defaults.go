package plans

import (
	"fmt"
	"math"
	"strings"
)

func applySpecDefaults(s Spec) Spec {
	s = ApplyStylePreset(s)
	if s.Name == "" {
		s.Name = "Custom Electric Guitar"
	}
	if s.Handedness == "" {
		s.Handedness = handednessRight
	}
	if s.Strings <= 0 {
		s.Strings = 6
	}
	if s.Body.Shape == "" {
		s.Body.Shape = "custom"
	}
	if s.Body.OutlineMode == "" {
		s.Body.OutlineMode = outlineSpline
	}
	if s.Body.SplineSegmentsPerPoint <= 0 {
		s.Body.SplineSegmentsPerPoint = DefaultSplineSegmentsPerPoint
	}
	if s.Neck.BoardOverhangMM <= 0 {
		s.Neck.BoardOverhangMM = DefaultBoardOverhangMM
	}
	if s.Neck.FretSlotDepthMM <= 0 {
		s.Neck.FretSlotDepthMM = 2.0
	}
	s = defaultControlAccess(s)
	for i := range s.Knobs {
		if s.Knobs[i].HoleDiameterMM <= 0 {
			s.Knobs[i].HoleDiameterMM = 9.5
		}
	}
	if s.Jack != nil {
		if s.Jack.Type == "" || s.Jack.Type == FaceTop {
			s.Jack.Type = jackFace
		}
	}
	return s
}

func defaultControlAccess(s Spec) Spec {
	if s.ControlCavity.Access == "" {
		switch s.ControlCavity.Side {
		case FaceTop, accessFront:
			s.ControlCavity.Access = accessFront
		case accessRear, "back":
			s.ControlCavity.Access = accessRear
		default:
			if s.Body.Shape == "st" || s.Body.Shape == "te" {
				s.ControlCavity.Access = accessFront
			} else {
				s.ControlCavity.Access = accessRear
			}
		}
	}
	if s.ControlCavity.Side == "" {
		if s.ControlCavity.Access == accessFront {
			s.ControlCavity.Side = FaceTop
		} else {
			s.ControlCavity.Side = accessRear
		}
	}
	return s
}

func computeDatumOrigin(datum string, s Spec, fb FretboardLayout) Point {
	switch datum {
	case DatumCenterlineNut:
		return Point{
			X: (fb.NutBass.X + fb.NutTreble.X) / 2.0,
			Y: 0,
		}
	case DatumNeckPocket:
		return s.Neck.Pocket.Center
	default:
		return Point{
			X: s.Bridge.Center.X,
			Y: 0,
		}
	}
}

func resolveOptions(opts Options) (edgeMargin, routeWeb, floorMM, potClearance, switchCavity, bitDiameter float64, datum string, err error) {
	values := []struct {
		value, fallback float64
		name            string
		positive        bool
	}{
		{opts.EdgeMarginMM, DefaultEdgeMarginMM, "EdgeMarginMM", false},
		{opts.RouteWebMM, DefaultRouteWebMM, "RouteWebMM", false},
		{opts.FloorMM, DefaultFloorMM, "FloorMM", false},
		{opts.PotClearanceMM, DefaultPotClearanceMM, "PotClearanceMM", false},
		{opts.SwitchCavityMM, DefaultSwitchCavityMM, "SwitchCavityMM", true},
		{opts.BitDiameterMM, DefaultBitDiameterMM, "BitDiameterMM", true},
	}
	resolved := make([]float64, len(values))
	for i, option := range values {
		v := option.value
		if v == 0 {
			v = option.fallback
		}
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || (option.positive && v == 0) {
			msg := "Options.%s %v mm is below the 0.00 mm minimum limit; set %s >= 0 mm."
			if option.positive {
				msg = "Options.%s %v mm is at or below the 0.00 mm limit; set %s > 0 mm."
			}
			return 0, 0, 0, 0, 0, 0, "", &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf(msg, option.name, v, option.name), Err: ErrInvalidSpec}
		}
		resolved[i] = v
	}
	datum = strings.ToLower(strings.TrimSpace(opts.Datum))
	if datum == "" {
		datum = DatumCenterlineBridge
	}
	switch datum {
	case DatumCenterlineBridge, DatumCenterlineNut, DatumNeckPocket:
	default:
		return 0, 0, 0, 0, 0, 0, "", &ValidationError{Code: CodeInvalidSpec, Element: "Options.Datum", Msg: fmt.Sprintf("Options.Datum %q is invalid (allowed: %q, %q, %q); set Datum to one of the supported zero-datum modes.", opts.Datum, DatumCenterlineBridge, DatumCenterlineNut, DatumNeckPocket), Err: ErrInvalidSpec}
	}
	return resolved[0], resolved[1], resolved[2], resolved[3], resolved[4], resolved[5], datum, nil
}

func isTremoloBridge(bridgeType string) bool {
	switch bridgeType {
	case "trem", "trem_2point", bridgeVintageTrem, bridgeTremolo, bridgeFloydRoseRecessed:
		return true
	default:
		return false
	}
}
