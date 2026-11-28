package plans

import (
	"fmt"
	"math"
)

func buildBridgeLayers(normalized Spec, fretboard FretboardLayout, floorMM float64) (Layer, Layer, Layer, Layer, Layer) {
	// 4. BRIDGE, TREM_BLOCK_ROUTE, TREM_SPRING_CAVITY, BACK_PLATE, STRING_FERRULE
	isTrem := isTremoloBridge(normalized.Bridge.Type)
	bridgeRoutes, bridgeLayerDepth := makeBridgeRoutes(normalized, isTrem)
	saddleHalf := normalized.Bridge.StringSpacingMM / 2
	if saddleHalf <= 0 {
		saddleHalf = 26.25
	}
	bridgeLayer := Layer{
		Name:    LayerBridge,
		Face:    FaceTop,
		DepthMM: bridgeLayerDepth,
		Routes:  bridgeRoutes,
		Lines: []Line{
			{
				Name:    "bridge-saddle-line",
				Start:   Point{X: fretboard.BridgeBass.X, Y: -saddleHalf},
				End:     Point{X: fretboard.BridgeTreble.X, Y: saddleHalf},
				DepthMM: 0,
				Face:    FaceTop,
			},
		},
	}

	tremBlockLayer, tremSpringLayer, backPlateLayer := makeTremLayers(normalized, floorMM, isTrem)

	var ferruleHoles []Hole
	var ferruleDepth float64
	if !isTrem && normalized.Bridge.StringThrough {
		ferruleDepth = 8.0
		strCount := normalized.Strings
		ang := normalized.Bridge.AngleDeg * math.Pi / 180.0
		cosA, sinA := math.Cos(ang), math.Sin(ang)
		const ferruleSetbackMM = 16.0
		for i := 0; i < strCount; i++ {
			frac := 0.0
			if strCount > 1 {
				frac = float64(i)/float64(strCount-1) - 0.5
			}
			localX := -ferruleSetbackMM
			localY := frac * (2 * saddleHalf)
			pt := Point{
				X: normalized.Bridge.Center.X + localX*cosA - localY*sinA,
				Y: normalized.Bridge.Center.Y + localX*sinA + localY*cosA,
			}
			ferruleHoles = append(ferruleHoles, Hole{
				Name:       fmt.Sprintf("string-ferrule-%d", strCount-i),
				Center:     pt,
				DiameterMM: 8.0,
				DepthMM:    ferruleDepth,
				Face:       FaceBack,
			})
		}
	}
	ferruleLayer := Layer{
		Name:    LayerStringFerrules,
		Face:    FaceBack,
		DepthMM: ferruleDepth,
		Holes:   ferruleHoles,
	}

	return bridgeLayer, tremBlockLayer, tremSpringLayer, backPlateLayer, ferruleLayer
}

func makeBridgeRoutes(normalized Spec, isTrem bool) ([]Route, float64) {
	bridgeCenter := normalized.Bridge.Center
	if normalized.Bridge.RouteCenter != nil {
		bridgeCenter = *normalized.Bridge.RouteCenter
	}
	var bridgeRoutes []Route
	bridgeLayerDepth := normalized.Bridge.RouteDepthMM
	if !(normalized.Bridge.LengthMM > 0 && normalized.Bridge.WidthMM > 0) {
		return bridgeRoutes, bridgeLayerDepth
	}

	bridgePoly := RoundedRect(
		bridgeCenter,
		normalized.Bridge.LengthMM,
		normalized.Bridge.WidthMM,
		normalized.Bridge.CornerRadiusMM,
		normalized.Bridge.AngleDeg*math.Pi/180.0,
		4,
	)
	op := operationReference
	routeDepth := normalized.Bridge.RouteDepthMM
	through := routeDepth >= normalized.Body.ThicknessMM-1e-6 && routeDepth > 0
	if isTrem {
		// Tremolo through-block + rear spring cavity live on dedicated layers;
		// BRIDGE holds the top plate reference footprint unless an explicit
		// non-through recess was requested.
		if through {
			op = operationReference
			routeDepth = 0
			through = false
			bridgeLayerDepth = 0
		} else if routeDepth > 0 {
			op = operationPocket
		}
	} else if routeDepth > 0 {
		op = operationPocket
	}
	bridgeRoutes = append(bridgeRoutes, Route{
		Name:      fmt.Sprintf("bridge-%s", normalized.Bridge.Type),
		Points:    bridgePoly,
		Closed:    true,
		DepthMM:   routeDepth,
		Through:   through,
		Face:      FaceTop,
		Operation: op,
	})

	return bridgeRoutes, bridgeLayerDepth
}

func makeTremLayers(normalized Spec, floorMM float64, isTrem bool) (Layer, Layer, Layer) {
	var tremBlockRoutes []Route
	var tremBlockDepth float64
	var tremSpringRoutes []Route
	var tremSpringHoles []Hole
	var tremSpringDepth float64
	var backPlateRoutes []Route
	var backPlateHoles []Hole
	var backPlateDepth float64
	if !isTrem {
		return Layer{Name: LayerTremBlockRoute, Face: FaceTop}, Layer{Name: LayerTremSpringCavity, Face: FaceBack}, Layer{Name: LayerBackPlate, Face: FaceBack}
	}

	blockCenter := Point{X: normalized.Bridge.Center.X - 6.0, Y: 0}
	if normalized.Bridge.RouteCenter != nil {
		blockCenter = *normalized.Bridge.RouteCenter
	}
	blockLenX := 22.0
	if normalized.Bridge.Type == bridgeFloydRoseRecessed {
		blockLenX = 29.6 // Floyd Rose thru-block slot 29.6 mm (1.165")
	}
	tremBlockDepth = normalized.Body.ThicknessMM
	tremBlockRoutes = append(tremBlockRoutes, Route{
		Name:      routeTremBlock,
		Points:    RoundedRect(blockCenter, blockLenX, 74.0, 3.0, 0, 4),
		Closed:    true,
		DepthMM:   tremBlockDepth,
		Through:   true,
		Face:      FaceTop,
		Operation: "through",
	})

	springLenX := 110.0
	springWidthY := 58.0
	springTargetDepth := 16.0
	blockPocketTargetDepth := 28.0
	if p, ok := PresetForStyle(normalized.Style); ok {
		if p.TremSpringLengthMM > 0 {
			springLenX = p.TremSpringLengthMM
		}
		if p.TremSpringWidthMM > 0 {
			springWidthY = p.TremSpringWidthMM
		}
		if p.TremSpringDepthMM > 0 {
			springTargetDepth = p.TremSpringDepthMM
		}
		if p.TremBlockPocketDepthMM > 0 {
			blockPocketTargetDepth = p.TremBlockPocketDepthMM
		}
	}

	// Spring cavity starts at the tremolo block route and extends toward the neck (+X).
	springCenter := Point{X: blockCenter.X + 46.0, Y: 0}
	mainSpringDepth := math.Min(springTargetDepth, normalized.Body.ThicknessMM-floorMM)
	if mainSpringDepth < 12.0 {
		mainSpringDepth = math.Min(springTargetDepth, normalized.Body.ThicknessMM*0.4)
	}
	tremSpringDepth = mainSpringDepth
	tremSpringRoutes = append(tremSpringRoutes, Route{
		Name:      "trem-spring-cavity",
		Points:    RoundedRect(springCenter, springLenX, springWidthY, 8.0, 0, 4),
		Closed:    true,
		DepthMM:   mainSpringDepth,
		Face:      FaceBack,
		Operation: operationPocket,
	})
	if normalized.Bridge.Type == bridgeFloydRoseRecessed {
		// Floyd Rose stepped rear cavity deepens around the block end (28 mm).
		blockPocketDepth := math.Min(blockPocketTargetDepth, normalized.Body.ThicknessMM-floorMM)
		if blockPocketDepth < 12.0 {
			blockPocketDepth = math.Min(blockPocketTargetDepth, normalized.Body.ThicknessMM*0.65)
		}
		tremSpringRoutes = append(tremSpringRoutes, Route{
			Name:      "trem-block-pocket",
			Points:    RoundedRect(blockCenter, 36.0, 62.0, 6.0, 0, 4),
			Closed:    true,
			DepthMM:   blockPocketDepth,
			Face:      FaceBack,
			Operation: operationPocket,
		})
		if blockPocketDepth > tremSpringDepth {
			tremSpringDepth = blockPocketDepth
		}
	}
	clawX := springCenter.X + springLenX/2
	tremSpringHoles = []Hole{
		{
			Name:       "trem-claw-screw-bass",
			Center:     Point{X: clawX, Y: -15.0},
			DiameterMM: 3.0,
			DepthMM:    25.0,
			Face:       FaceBack,
		},
		{
			Name:       "trem-claw-screw-treble",
			Center:     Point{X: clawX, Y: 15.0},
			DiameterMM: 3.0,
			DepthMM:    25.0,
			Face:       FaceBack,
		},
	}

	backPlateDepth = 2.5
	backPlateRoutes = append(backPlateRoutes, Route{
		Name:      "back-plate",
		Points:    RoundedRect(springCenter, 136.0, 84.0, 8.0, 0, 4),
		Closed:    true,
		DepthMM:   backPlateDepth,
		Face:      FaceBack,
		Operation: operationPlate,
	})
	for i, pt := range []Point{
		{X: springCenter.X - 63.0, Y: -37.0},
		{X: springCenter.X, Y: -37.0},
		{X: springCenter.X + 63.0, Y: -37.0},
		{X: springCenter.X + 63.0, Y: 37.0},
		{X: springCenter.X, Y: 37.0},
		{X: springCenter.X - 63.0, Y: 37.0},
	} {
		backPlateHoles = append(backPlateHoles, Hole{
			Name:       fmt.Sprintf("back-plate-screw-%d", i+1),
			Center:     pt,
			DiameterMM: 2.5,
			DepthMM:    12.0,
			Face:       FaceBack,
		})
	}

	tremBlockLayer := Layer{
		Name:    LayerTremBlockRoute,
		Face:    FaceTop,
		DepthMM: tremBlockDepth,
		Routes:  tremBlockRoutes,
	}
	tremSpringLayer := Layer{
		Name:    LayerTremSpringCavity,
		Face:    FaceBack,
		DepthMM: tremSpringDepth,
		Routes:  tremSpringRoutes,
		Holes:   tremSpringHoles,
	}
	backPlateLayer := Layer{
		Name:    LayerBackPlate,
		Face:    FaceBack,
		DepthMM: backPlateDepth,
		Routes:  backPlateRoutes,
		Holes:   backPlateHoles,
	}

	return tremBlockLayer, tremSpringLayer, backPlateLayer
}
