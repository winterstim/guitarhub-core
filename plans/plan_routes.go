package plans

import (
	"fmt"
	"math"
)

type structuralRoute struct {
	Layer   string
	Name    string
	Face    string
	DepthMM float64
	Through bool
	Points  []Point
}

func sameRouteAssembly(a, b structuralRoute) bool {
	if isTremPart(a.Name) && isTremPart(b.Name) {
		return true
	}
	if routePair(a.Name, b.Name, routeControlCavity, routeControlPlate) || routePair(a.Name, b.Name, routeSwitchCavity, routeSwitchPlate) {
		return true
	}
	return (a.Name == routeSwitchSlot && isSwitchAssembly(b.Name)) || (b.Name == routeSwitchSlot && isSwitchAssembly(a.Name))
}

func isTremPart(name string) bool {
	switch name {
	case routeTremBlock, "trem-spring-cavity", "trem-block-pocket", "back-plate":
		return true
	}
	return false
}

func routePair(a, b, x, y string) bool { return (a == x && b == y) || (a == y && b == x) }

func isSwitchAssembly(name string) bool {
	switch name {
	case routeControlCavity, routeSwitchCavity, routeControlPlate, routeSwitchPlate:
		return true
	}
	return false
}

func validateRouteWebs(layers []Layer, bodyThicknessMM float64, bodyShape string, routeWebMM, floorMM float64) error {
	routes := structuralRoutes(layers)
	for i := range routes {
		for j := i + 1; j < len(routes); j++ {
			if err := validateRoutePair(routes[i], routes[j], bodyThicknessMM, bodyShape, routeWebMM, floorMM); err != nil {
				return err
			}
		}
	}
	return nil
}

func structuralRoutes(layers []Layer) []structuralRoute {
	checkLayers := map[string]bool{
		LayerNeckPocket:       true,
		LayerPickupRoutes:     true,
		LayerControlCavity:    true,
		LayerControlPlate:     true,
		LayerSwitchCavity:     true,
		LayerBridge:           true,
		LayerTremBlockRoute:   true,
		LayerTremSpringCavity: true,
		LayerBackPlate:        true,
	}

	var routes []structuralRoute
	for _, layer := range layers {
		if !checkLayers[layer.Name] {
			continue
		}
		for _, r := range layer.Routes {
			if !r.Closed || len(r.Points) < 3 || r.DepthMM <= 0 || r.Operation == operationReference || r.Operation == "wire-channel" {
				continue
			}
			face := r.Face
			if face == "" {
				face = layer.Face
			}
			if face == "" {
				face = FaceTop
			}
			routes = append(routes, structuralRoute{
				Layer:   layer.Name,
				Name:    r.Name,
				Face:    face,
				DepthMM: r.DepthMM,
				Through: r.Through,
				Points:  r.Points,
			})
		}
	}

	return routes
}

func validateRoutePair(a, b structuralRoute, bodyThicknessMM float64, bodyShape string, routeWebMM, floorMM float64) error {
	const eps = 1e-6
	if sameRouteAssembly(a, b) {
		return nil
	}
	sharesTop := (a.Face == FaceTop || a.Through) && (b.Face == FaceTop || b.Through)
	sharesBack := (a.Face == FaceBack || a.Through) && (b.Face == FaceBack || b.Through)
	gap := PolygonDistance(a.Points, b.Points)

	if sharesTop || sharesBack {
		if gap < routeWebMM-eps {
			return &ValidationError{
				Code:         CodeRoutesTooClose,
				Layer:        a.Layer,
				Element:      a.Name,
				OtherLayer:   b.Layer,
				OtherElement: b.Name,
				GapMM:        gap,
				BodyShape:    bodyShape,
				Msg: fmt.Sprintf("%s (%s) and %s (%s) have %.2f mm web, below the %.2f mm minimum limit; increase spacing or shrink a route.",
					a.Name, a.Layer, b.Name, b.Layer, gap, routeWebMM),
				Err: ErrRoutesTooClose,
			}
		}
		return nil
	}

	// Opposite non-through faces: check remaining floor where routes overlap in plan view.
	if gap == 0 {
		floor := bodyThicknessMM - a.DepthMM - b.DepthMM
		if floor < floorMM-eps {
			return &ValidationError{
				Code:         CodeRoutesTooClose,
				Layer:        a.Layer,
				Element:      a.Name,
				OtherLayer:   b.Layer,
				OtherElement: b.Name,
				GapMM:        floor,
				BodyShape:    bodyShape,
				Msg: fmt.Sprintf("%s (%s, %.1f mm) and %s (%s, %.1f mm) leave %.2f mm floor, below the %.2f mm minimum limit; reduce depth or separate them.",
					a.Name, a.Layer, a.DepthMM, b.Name, b.Layer, b.DepthMM, floor, floorMM),
				Err: ErrRoutesTooClose,
			}
		}
	}
	return nil
}

func switchIsSeparate(knobs []KnobSpec, sw *SwitchSpec) bool {
	if sw == nil {
		return false
	}
	if sw.SeparateCavity != nil {
		return *sw.SeparateCavity
	}
	if len(knobs) == 0 {
		return true
	}
	minDist := math.Inf(1)
	allOppositeSide := math.Abs(sw.Center.Y) > 15.0
	for _, k := range knobs {
		d := math.Hypot(sw.Center.X-k.Center.X, sw.Center.Y-k.Center.Y)
		if d < minDist {
			minDist = d
		}
		if math.Abs(k.Center.Y) <= 15.0 || k.Center.Y*sw.Center.Y >= 0 {
			allOppositeSide = false
		}
	}
	return allOppositeSide || minDist > 85.0
}

func switchControlDisks(sw *SwitchSpec, potClearanceMM float64) []ControlDisk {
	if sw.SlotLengthMM > 0 {
		halfLen := sw.SlotLengthMM / 2
		ang := sw.AngleDeg * math.Pi / 180.0
		dx, dy := halfLen*math.Cos(ang), halfLen*math.Sin(ang)
		slotR := math.Max(sw.SlotWidthMM/2, 2.0) + potClearanceMM
		return []ControlDisk{
			{Center: Point{X: sw.Center.X - dx, Y: sw.Center.Y - dy}, RadiusMM: slotR},
			{Center: Point{X: sw.Center.X + dx, Y: sw.Center.Y + dy}, RadiusMM: slotR},
		}
	}
	holeR := sw.HoleDiameterMM / 2
	if holeR <= 0 {
		holeR = 6.25
	}
	return []ControlDisk{{Center: sw.Center, RadiusMM: holeR + potClearanceMM}}
}

func validateRoutesInsideOutline(layers []Layer, outline []Point, bodyShape string, edgeMarginMM float64) error {
	checkRouteLayer := map[string]bool{
		LayerNeckPocket:       true,
		LayerPickupRoutes:     true,
		LayerControlCavity:    true,
		LayerControlPlate:     true,
		LayerSwitchCavity:     true,
		LayerBridge:           true,
		LayerTremBlockRoute:   true,
		LayerTremSpringCavity: true,
		LayerBackPlate:        true,
	}
	checkHoleLayer := map[string]bool{
		LayerHoles:            true,
		LayerControlPlate:     true,
		LayerTremSpringCavity: true,
		LayerBackPlate:        true,
		LayerStringFerrules:   true,
	}
	for _, layer := range layers {
		if err := validateLayerInside(layer, outline, bodyShape, edgeMarginMM, checkRouteLayer, checkHoleLayer); err != nil {
			return err
		}
	}
	return nil
}

func validateLayerInside(layer Layer, outline []Point, bodyShape string, edgeMarginMM float64, checkRouteLayer, checkHoleLayer map[string]bool) error {
	const eps = 1e-6
	if err := validateLayerRoutesInside(layer, outline, bodyShape, edgeMarginMM, checkRouteLayer); err != nil {
		return err
	}
	if checkHoleLayer[layer.Name] {
		for _, h := range layer.Holes {
			if h.EdgeMarker || h.DiameterMM <= 0 {
				continue
			}
			inside, clearance := CircleClearanceToOutline(h.Center, h.DiameterMM/2, outline)
			if !inside || clearance < edgeMarginMM-eps {
				return &ValidationError{
					Code:      CodeRouteOutsideOutline,
					Layer:     layer.Name,
					Element:   h.Name,
					BodyShape: bodyShape,
					Msg: fmt.Sprintf("%s hole %q has %.2f mm edge clearance, below the %.2f mm minimum limit; move or shrink it inside the outline.",
						layer.Name, h.Name, clearance, edgeMarginMM),
					Err: ErrRouteOutsideOutline,
				}
			}
		}
	}
	return nil
}

func validateLayerRoutesInside(layer Layer, outline []Point, bodyShape string, edgeMarginMM float64, checkRouteLayer map[string]bool) error {
	const eps = 1e-6
	if checkRouteLayer[layer.Name] {
		for _, r := range layer.Routes {
			if !r.Closed || len(r.Points) < 3 {
				continue
			}
			inside, clearance := PolygonClearanceToOutline(r.Points, outline)
			if !inside || clearance < edgeMarginMM-eps {
				return &ValidationError{
					Code:      CodeRouteOutsideOutline,
					Layer:     layer.Name,
					Element:   r.Name,
					BodyShape: bodyShape,
					Msg: fmt.Sprintf("%s route %q has %.2f mm edge clearance, below the %.2f mm minimum limit; move or shrink it inside the outline.",
						layer.Name, r.Name, clearance, edgeMarginMM),
					Err: ErrRouteOutsideOutline,
				}
			}
		}
	}

	return nil
}
