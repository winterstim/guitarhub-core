package plans

import (
	"fmt"
	"math"
)

func makeSwitchLayer(normalized Spec, cavityFace string, separateSwitch bool, cavityDepth, switchCavityMM float64) Layer {
	var switchRoutes []Route
	switchLayerDepth := 0.0
	if sw := normalized.Switch; sw != nil && separateSwitch {
		switchLayerDepth = sw.DepthMM
		if switchLayerDepth <= 0 {
			switchLayerDepth = cavityDepth
		}
		if switchLayerDepth <= 0 {
			switchLayerDepth = 34.0
		}
		switchRoutes = append(switchRoutes, Route{
			Name:      routeSwitchCavity,
			Points:    CirclePolygon(sw.Center, switchCavityMM/2, 36),
			Closed:    true,
			DepthMM:   switchLayerDepth,
			Face:      cavityFace,
			Operation: operationPocket,
		})
		if sw.SlotLengthMM > 0 && sw.SlotWidthMM > 0 {
			poly := RoundedRect(
				sw.Center,
				sw.SlotLengthMM,
				sw.SlotWidthMM,
				sw.SlotWidthMM/2,
				sw.AngleDeg*math.Pi/180.0,
				3,
			)
			switchRoutes = append(switchRoutes, Route{
				Name:      routeSwitchSlot,
				Points:    poly,
				Closed:    true,
				DepthMM:   switchLayerDepth,
				Through:   cavityFace == FaceBack && switchLayerDepth >= normalized.Body.ThicknessMM-1e-6,
				Face:      cavityFace,
				Operation: "slot",
			})
		}
	}
	switchLayer := Layer{
		Name:    LayerSwitchCavity,
		Face:    cavityFace,
		DepthMM: switchLayerDepth,
		Routes:  switchRoutes,
	}

	return switchLayer
}

func makeControlLayers(normalized Spec, cavityFace string, separateSwitch bool, cavityDepth, switchCavityMM float64, flattened []Point, neighborLayers []Layer, edgeMarginMM, routeWebMM, floorMM, potClearanceMM float64) (Layer, Layer) {
	var cavityRoutes []Route
	var mainCavityPoly []Point
	switch {
	case len(normalized.ControlCavity.Polygon) >= 3:
		mainCavityPoly = make([]Point, len(normalized.ControlCavity.Polygon))
		copy(mainCavityPoly, normalized.ControlCavity.Polygon)
	case len(normalized.Knobs) > 0:
		mainCavityPoly = fitControlCavity(
			normalized.Knobs,
			normalized.Switch,
			separateSwitch,
			cavityFace,
			cavityDepth,
			normalized.Body.ThicknessMM,
			flattened,
			neighborLayers,
			edgeMarginMM,
			routeWebMM,
			floorMM,
			potClearanceMM,
		)
	case normalized.ControlCavity.LengthMM > 0 && normalized.ControlCavity.WidthMM > 0:
		mainCavityPoly = RoundedRect(
			normalized.ControlCavity.Center,
			normalized.ControlCavity.LengthMM,
			normalized.ControlCavity.WidthMM,
			normalized.ControlCavity.CornerRadiusMM,
			0,
			4,
		)
	}
	if len(mainCavityPoly) >= 3 {
		cavityRoutes = append(cavityRoutes, Route{
			Name:      routeControlCavity,
			Points:    mainCavityPoly,
			Closed:    true,
			DepthMM:   cavityDepth,
			Face:      cavityFace,
			Operation: operationPocket,
		})
	}
	if sw := normalized.Switch; sw != nil && !separateSwitch && sw.SlotLengthMM > 0 && sw.SlotWidthMM > 0 {
		swDepth := sw.DepthMM
		if swDepth <= 0 {
			swDepth = cavityDepth
		}
		poly := RoundedRect(
			sw.Center,
			sw.SlotLengthMM,
			sw.SlotWidthMM,
			sw.SlotWidthMM/2,
			sw.AngleDeg*math.Pi/180.0,
			3,
		)
		cavityRoutes = append(cavityRoutes, Route{
			Name:      routeSwitchSlot,
			Points:    poly,
			Closed:    true,
			DepthMM:   swDepth,
			Through:   cavityFace == FaceBack && swDepth >= normalized.Body.ThicknessMM-1e-6,
			Face:      cavityFace,
			Operation: "slot",
		})
	}
	cavityLayer := Layer{
		Name:    LayerControlCavity,
		Face:    cavityFace,
		DepthMM: cavityDepth,
		Routes:  cavityRoutes,
	}

	controlPlateLayer := makeControlPlate(normalized.Switch, cavityFace, separateSwitch, switchCavityMM, mainCavityPoly)

	return cavityLayer, controlPlateLayer
}

func makeControlPlate(swSpec *SwitchSpec, cavityFace string, separateSwitch bool, switchCavityMM float64, mainCavityPoly []Point) Layer {
	var controlPlateRoutes []Route
	var controlPlateHoles []Hole
	var controlPlateDepth float64
	if cavityFace == FaceBack && len(mainCavityPoly) >= 3 {
		controlPlateDepth = 2.5
		if platePoly, plateErr := OffsetPolygon(mainCavityPoly, 8.0); plateErr == nil {
			controlPlateRoutes = append(controlPlateRoutes, Route{
				Name:      routeControlPlate,
				Points:    platePoly,
				Closed:    true,
				DepthMM:   controlPlateDepth,
				Face:      FaceBack,
				Operation: operationPlate,
			})
		}
		if screwRing, screwErr := OffsetPolygon(mainCavityPoly, 4.0); screwErr == nil && len(screwRing) >= 4 {
			for i := 0; i < 4; i++ {
				idx := (i * len(screwRing)) / 4
				controlPlateHoles = append(controlPlateHoles, Hole{
					Name:       fmt.Sprintf("control-plate-screw-%d", i+1),
					Center:     screwRing[idx],
					DiameterMM: 2.5,
					DepthMM:    12.0,
					Face:       FaceBack,
				})
			}
		}
		if sw := swSpec; sw != nil && separateSwitch {
			swPlateR := switchCavityMM/2 + 6.0
			controlPlateRoutes = append(controlPlateRoutes, Route{
				Name:      routeSwitchPlate,
				Points:    CirclePolygon(sw.Center, swPlateR, 36),
				Closed:    true,
				DepthMM:   controlPlateDepth,
				Face:      FaceBack,
				Operation: operationPlate,
			})
			screwR := switchCavityMM/2 + 3.0
			controlPlateHoles = append(controlPlateHoles,
				Hole{Name: "switch-plate-screw-1", Center: Point{X: sw.Center.X, Y: sw.Center.Y - screwR}, DiameterMM: 2.5, DepthMM: 12.0, Face: FaceBack},
				Hole{Name: "switch-plate-screw-2", Center: Point{X: sw.Center.X, Y: sw.Center.Y + screwR}, DiameterMM: 2.5, DepthMM: 12.0, Face: FaceBack},
			)
		}
	}
	controlPlateLayer := Layer{
		Name:    LayerControlPlate,
		Face:    FaceBack,
		DepthMM: controlPlateDepth,
		Routes:  controlPlateRoutes,
		Holes:   controlPlateHoles,
	}

	return controlPlateLayer
}
