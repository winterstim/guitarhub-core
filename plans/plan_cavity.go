package plans

import (
	"math"
)

func fitControlCavity(
	knobs []KnobSpec,
	sw *SwitchSpec,
	separateSwitch bool,
	cavityFace string,
	cavityDepth float64,
	bodyThickness float64,
	outline []Point,
	neighbors []Layer,
	edgeMarginMM, routeWebMM, floorMM, potClearanceMM float64,
) []Point {
	var active []neighborInfo
	for _, nl := range neighbors {
		for _, r := range nl.Routes {
			if !r.Closed || len(r.Points) < 3 || r.DepthMM <= 0 || r.Operation == operationReference || r.Operation == "wire-channel" {
				continue
			}
			active = append(active, neighborInfo{layer: nl.Name, route: r})
		}
	}

	fit := cavityFit{knobs: knobs, sw: sw, separateSwitch: separateSwitch, cavityFace: cavityFace, cavityDepth: cavityDepth, bodyThickness: bodyThickness, outline: outline, active: active, edgeMarginMM: edgeMarginMM, routeWebMM: routeWebMM, floorMM: floorMM}

	initial := fit.makeHull(potClearanceMM)

	if fit.candidateOK(initial) {
		return initial
	}

	// Step 1: reduce pot clearance down to MinPotClearanceMM (4 mm).
	minClr := math.Min(potClearanceMM, MinPotClearanceMM)
	for clr := math.Floor(potClearanceMM) - 1.0; clr >= minClr; clr -= 1.0 {
		cand := fit.makeHull(clr)
		if fit.candidateOK(cand) {
			return cand
		}
	}

	if candidate := fit.shiftedCavity(potClearanceMM, minClr); candidate != nil {
		return candidate
	}

	return initial
}

type neighborInfo struct {
	layer string
	route Route
}
type cavityFit struct {
	knobs                             []KnobSpec
	sw                                *SwitchSpec
	separateSwitch                    bool
	cavityFace                        string
	cavityDepth, bodyThickness        float64
	outline                           []Point
	active                            []neighborInfo
	edgeMarginMM, routeWebMM, floorMM float64
}

func (f cavityFit) makeHull(clearance float64) []Point {
	disks := make([]ControlDisk, 0, len(f.knobs)+2)
	for _, k := range f.knobs {
		holeR := k.HoleDiameterMM / 2
		if holeR <= 0 {
			holeR = 4.75
		}
		disks = append(disks, ControlDisk{
			Center:   k.Center,
			RadiusMM: holeR + clearance,
		})
	}
	if f.sw != nil && !f.separateSwitch {
		disks = append(disks, switchControlDisks(f.sw, clearance)...)
	}
	return ConvexHullOfDisks(disks, 36)
}

func (f cavityFit) holesFitInside(poly []Point) bool {
	for _, k := range f.knobs {
		r := k.HoleDiameterMM / 2
		if r <= 0 {
			r = 4.75
		}
		in, clr := CircleClearanceToOutline(k.Center, r, poly)
		if !in || clr < 0.25 {
			return false
		}
	}
	return f.switchFits(poly)
}

func (f cavityFit) candidateOK(poly []Point) bool {
	in, edgeClr := PolygonClearanceToOutline(poly, f.outline)
	if !in || edgeClr < f.edgeMarginMM-1e-6 {
		return false
	}
	if !f.holesFitInside(poly) {
		return false
	}
	var platePoly []Point
	if f.cavityFace == FaceBack {
		if p, err := OffsetPolygon(poly, 8.0); err == nil {
			pIn, pEdge := PolygonClearanceToOutline(p, f.outline)
			if !pIn || pEdge < f.edgeMarginMM-1e-6 {
				return false
			}
			platePoly = p
		}
	}

	return f.neighborsClear(poly, platePoly)
}

func (f cavityFit) shiftedCavity(potClearanceMM, minClr float64) []Point {
	// Step 2: slight rotation and repulsion shift away from closest violating neighbor.
	anglesDeg := []float64{0, -2, 2, -4, 4, -6, 6, -8, 8}
	for clr := math.Min(potClearanceMM, 6.0); clr >= minClr; clr -= 1.0 {
		base := f.makeHull(clr)
		cent := PolygonBounds(base).Center()

		repX, repY := f.repulsion(base, cent)

		for _, shift := range []float64{0, 1.5, 3.0, 4.5} {
			for _, ang := range anglesDeg {
				cand := RotatePolygon(base, cent, ang*math.Pi/180.0)
				if shift > 0 && (repX != 0 || repY != 0) {
					cand = TranslatePolygon(cand, shift*repX, shift*repY)
				}
				if f.candidateOK(cand) {
					return cand
				}
			}
		}
	}

	return nil
}

func (f cavityFit) switchFits(poly []Point) bool {
	if f.sw == nil || f.separateSwitch {
		return true
	}

	if f.sw.SlotLengthMM > 0 {
		ang := f.sw.AngleDeg * math.Pi / 180.0
		hl := f.sw.SlotLengthMM / 2
		for _, sgn := range []float64{-1, 1} {
			pt := Point{X: f.sw.Center.X + sgn*hl*math.Cos(ang), Y: f.sw.Center.Y + sgn*hl*math.Sin(ang)}
			in, clr := CircleClearanceToOutline(pt, math.Max(f.sw.SlotWidthMM/2, 1.0), poly)
			if !in || clr < 0.25 {
				return false
			}
		}
	} else if f.sw.HoleDiameterMM > 0 {
		in, clr := CircleClearanceToOutline(f.sw.Center, f.sw.HoleDiameterMM/2, poly)
		if !in || clr < 0.25 {
			return false
		}
	}

	return true
}

func (f cavityFit) neighborsClear(poly, platePoly []Point) bool {
	for _, nb := range f.active {
		sharesSameFace := (nb.route.Face == f.cavityFace) || nb.route.Through
		gap := PolygonDistance(poly, nb.route.Points)
		if sharesSameFace {
			if gap < f.routeWebMM-1e-6 {
				return false
			}
		} else if gap == 0 && !nb.route.Through {
			if f.bodyThickness-f.cavityDepth-nb.route.DepthMM < f.floorMM-1e-6 {
				return false
			}
		}
		if len(platePoly) >= 3 && (nb.route.Face == FaceBack || nb.route.Through) {
			if PolygonDistance(platePoly, nb.route.Points) < f.routeWebMM-1e-6 {
				return false
			}
		}
	}
	return true
}

func (f cavityFit) repulsion(base []Point, cent Point) (float64, float64) {
	var repX, repY float64
	bestGap := math.Inf(1)
	for _, nb := range f.active {
		if (nb.route.Face == f.cavityFace) || nb.route.Through {
			if g := PolygonDistance(base, nb.route.Points); g < f.routeWebMM && g < bestGap {
				bestGap = g
				nbCent := PolygonBounds(nb.route.Points).Center()
				dx, dy := cent.X-nbCent.X, cent.Y-nbCent.Y
				if l := math.Hypot(dx, dy); l > 0 {
					repX, repY = dx/l, dy/l
				}
			}
		}
	}
	return repX, repY
}
