package plans

import (
	"fmt"
	"math"
	"strings"
)

// Face constants identifying top and back body surfaces.
const (
	FaceTop  = "top"
	FaceBack = "back"
)

// Canonical layer names in production plan output order.
const (
	LayerOutline          = "OUTLINE"
	LayerNeckPocket       = "NECK_POCKET"
	LayerPickupRoutes     = "PICKUP_ROUTES"
	LayerControlCavity    = "CONTROL_CAVITY"
	LayerControlPlate     = "CONTROL_PLATE"
	LayerSwitchCavity     = "SWITCH_CAVITY"
	LayerBridge           = "BRIDGE"
	LayerTremBlockRoute   = "TREM_BLOCK_ROUTE"
	LayerTremSpringCavity = "TREM_SPRING_CAVITY"
	LayerBackPlate        = "BACK_PLATE"
	LayerStringFerrules   = "STRING_FERRULE"
	LayerHoles            = "HOLES"
	LayerFretSlots        = "FRET_SLOTS"
	LayerDatum            = "DATUM"
	LayerCenterline       = "CENTERLINE"
	LayerText             = "TEXT"
)

// Supported CNC zero-datum modes for Options.Datum and Plan.Datum.
const (
	DatumCenterlineBridge = "centerline-bridge"
	DatumCenterlineNut    = "centerline-nut"
	DatumNeckPocket       = "neck-pocket"
)

// Default cavity, web, floor, and edge-clearance parameters (mm).
const (
	DefaultEdgeMarginMM   = 6.0
	DefaultRouteWebMM     = 6.0
	DefaultFloorMM        = 5.0
	DefaultPotClearanceMM = 10.0
	MinPotClearanceMM     = 4.0
	DefaultSwitchCavityMM = 32.0
	DefaultBitDiameterMM  = 6.35 // 1/4" router bit
)

// Options configures plan generation without performing any I/O.
type Options struct {
	// RoutingOffsetMM adds an offset toolpath route on the OUTLINE layer
	// (positive = outward clearance, negative = inward). Zero omits it.
	RoutingOffsetMM float64
	// SkipDefaultKeepouts disables built-in GuitarHub body shape keep-out zones
	// when validating custom shapes or experimental geometries.
	SkipDefaultKeepouts bool
	// SplineSegmentsPerPoint overrides Spec.Body.SplineSegmentsPerPoint when > 0.
	SplineSegmentsPerPoint int
	// EdgeMarginMM is the minimum distance in mm that closed routes and
	// non-edge-jack holes must stay inside the body outline (default 6 mm).
	EdgeMarginMM float64
	// RouteWebMM is the minimum wood web in mm between two distinct routes on
	// the same face (default 6 mm).
	RouteWebMM float64
	// FloorMM is the minimum remaining wood floor in mm between overlapping
	// top-face and back-face routes (default 5 mm).
	FloorMM float64
	// PotClearanceMM is the radial clearance in mm around each pot/switch
	// center circle when shaping CONTROL_CAVITY (default 10 mm).
	PotClearanceMM float64
	// SwitchCavityMM is the diameter in mm of a separate round switch pocket
	// on SWITCH_CAVITY when the switch sits apart from the knobs (default 32 mm).
	SwitchCavityMM float64
	// BitDiameterMM is the router bit diameter in mm used to validate inside
	// pocket corner radii (default 6.35 mm / 1/4").
	BitDiameterMM float64
	// Datum selects the CNC zero-datum reference (default "centerline-bridge";
	// allowed: "centerline-bridge", "centerline-nut", "neck-pocket").
	Datum string
}

// Warning is a non-blocking shop or luthier advisory attached to a Plan.
type Warning struct {
	Code     string `json:"code"`
	Category string `json:"category"` // "inference", "hardware", "geometry", "trademark"
	Element  string `json:"element,omitempty"`
	Msg      string `json:"msg"`
}

// Route is a polyline or closed polygon machining path with operation metadata.
type Route struct {
	Name      string  `json:"name"`
	Points    []Point `json:"points"`
	Closed    bool    `json:"closed"`
	DepthMM   float64 `json:"depthMM"`
	Through   bool    `json:"through,omitempty"`
	Face      string  `json:"face,omitempty"` // "top" or "back"
	Operation string  `json:"operation"`      // e.g. "profile", "pocket", "slot", "plate", "through", "reference", "wire-channel"
}

// Hole is a drilled bore or mounting hole.
type Hole struct {
	Name       string  `json:"name"`
	Center     Point   `json:"center"`
	DiameterMM float64 `json:"diameterMM"`
	DepthMM    float64 `json:"depthMM"`
	Through    bool    `json:"through,omitempty"`
	Face       string  `json:"face,omitempty"` // "top" or "back"
	EdgeMarker bool    `json:"edgeMarker,omitempty"`
}

// Line is a straight line segment (fret slots, centerlines, bridge saddle line).
type Line struct {
	Name    string  `json:"name"`
	Start   Point   `json:"start"`
	End     Point   `json:"end"`
	DepthMM float64 `json:"depthMM"`
	Face    string  `json:"face,omitempty"` // "top" or "back"
}

// TextItem is an annotation label placed on the TEXT layer.
type TextItem struct {
	Text     string  `json:"text"`
	Pos      Point   `json:"pos"`
	HeightMM float64 `json:"heightMM"`
	Anchor   string  `json:"anchor,omitempty"` // "start", "middle", "end"
}

// Layer groups production geometry for a single CNC/luthier operation layer.
type Layer struct {
	Name    string     `json:"name"`
	Face    string     `json:"face,omitempty"` // "top" or "back"
	DepthMM float64    `json:"depthMM"`
	Routes  []Route    `json:"routes,omitempty"`
	Holes   []Hole     `json:"holes,omitempty"`
	Lines   []Line     `json:"lines,omitempty"`
	Texts   []TextItem `json:"texts,omitempty"`
}

// Plan is the pure, deterministic, millimetre-unit production geometry produced
// by Generate.
type Plan struct {
	Spec        Spec            `json:"spec"`
	Datum       string          `json:"datum"`
	DatumOrigin Point           `json:"datumOrigin"`
	Bounds      Bounds          `json:"bounds"`
	BodyBounds  Bounds          `json:"bodyBounds"`
	BodyAreaMM2 float64         `json:"bodyAreaMM2"`
	BodyOutline []Point         `json:"bodyOutline"`
	Fretboard   FretboardLayout `json:"fretboard"`
	Layers      []Layer         `json:"layers"`
	Warnings    []Warning       `json:"warnings,omitempty"`
}

// Layer returns the named layer from the plan, if present.
func (p *Plan) Layer(name string) (*Layer, bool) {
	for i := range p.Layers {
		if p.Layers[i].Name == name {
			return &p.Layers[i], true
		}
	}
	return nil, false
}

// Generate validates spec, flattens the body outline, computes fret and hardware
// geometry, and returns a deterministic Plan in millimetres with all 16 layers.
// It performs zero I/O.
func Generate(spec Spec, opts Options) (Plan, error) {
	normalized := applySpecDefaults(spec)
	if err := validateSpecParams(normalized); err != nil {
		return Plan{}, err
	}
	edgeMarginMM, routeWebMM, floorMM, potClearanceMM, switchCavityMM, bitDiameterMM, datum, err := resolveOptions(opts)
	if err != nil {
		return Plan{}, err
	}

	shapeForKeepouts := normalized.Body.Shape
	if opts.SkipDefaultKeepouts {
		shapeForKeepouts = ""
	}

	// Validate control points before spline flattening.
	if err := ValidateOutline(normalized.Body.Outline, shapeForKeepouts, normalized.KeepoutZones); err != nil {
		return Plan{}, err
	}

	var flattened []Point
	if normalized.Body.OutlineMode == "polygon" {
		flattened = make([]Point, len(normalized.Body.Outline))
		copy(flattened, normalized.Body.Outline)
	} else {
		segs := normalized.Body.SplineSegmentsPerPoint
		if opts.SplineSegmentsPerPoint > 0 {
			segs = opts.SplineSegmentsPerPoint
		}
		flattened, err = FlattenOutline(normalized.Body.Outline, segs)
		if err != nil {
			return Plan{}, err
		}
		if err := ValidateOutline(flattened, shapeForKeepouts, normalized.KeepoutZones); err != nil {
			return Plan{}, err
		}
	}

	bodyBounds := PolygonBounds(flattened)
	bodyArea := PolygonArea(flattened)

	fretboard, err := ComputeFretboard(
		normalized.Neck.Scale,
		normalized.Neck.FretCount,
		normalized.Bridge.Center.X,
		normalized.Neck.NutWidthMM,
		normalized.Neck.EndWidthMM,
		normalized.Neck.BoardOverhangMM,
	)
	if err != nil {
		return Plan{}, err
	}

	// 1. OUTLINE
	outlineRoutes := []Route{
		{
			Name:      "body-outline",
			Points:    flattened,
			Closed:    true,
			DepthMM:   normalized.Body.ThicknessMM,
			Through:   true,
			Face:      FaceTop,
			Operation: "profile",
		},
	}
	if opts.RoutingOffsetMM != 0 {
		offsetPoly, err := OffsetPolygon(flattened, opts.RoutingOffsetMM)
		if err != nil {
			return Plan{}, err
		}
		outlineRoutes = append(outlineRoutes, Route{
			Name:      "body-outline-offset",
			Points:    offsetPoly,
			Closed:    true,
			DepthMM:   normalized.Body.ThicknessMM,
			Through:   true,
			Face:      FaceTop,
			Operation: "profile-offset",
		})
	}
	outlineLayer := Layer{
		Name:    LayerOutline,
		Face:    FaceTop,
		DepthMM: normalized.Body.ThicknessMM,
		Routes:  outlineRoutes,
	}

	// 2. NECK_POCKET
	pocketPoly := RoundedRect(
		normalized.Neck.Pocket.Center,
		normalized.Neck.Pocket.LengthMM,
		normalized.Neck.Pocket.WidthMM,
		normalized.Neck.Pocket.CornerRadiusMM,
		0,
		4,
	)
	neckPocketLayer := Layer{
		Name:    LayerNeckPocket,
		Face:    FaceTop,
		DepthMM: normalized.Neck.Pocket.DepthMM,
		Routes: []Route{
			{
				Name:      "neck-pocket",
				Points:    pocketPoly,
				Closed:    true,
				DepthMM:   normalized.Neck.Pocket.DepthMM,
				Face:      FaceTop,
				Operation: "pocket",
			},
		},
	}

	// 3. PICKUP_ROUTES
	var pickupRoutes []Route
	maxPickupDepth := 0.0
	for _, pu := range normalized.Pickups {
		poly := RoundedRect(
			pu.Center,
			pu.LengthMM,
			pu.WidthMM,
			pu.CornerRadiusMM,
			pu.AngleDeg*math.Pi/180.0,
			4,
		)
		pickupRoutes = append(pickupRoutes, Route{
			Name:      fmt.Sprintf("pickup-%s-%s", pu.Slot, pu.Type),
			Points:    poly,
			Closed:    true,
			DepthMM:   pu.DepthMM,
			Face:      FaceTop,
			Operation: "pocket",
		})
		if pu.DepthMM > maxPickupDepth {
			maxPickupDepth = pu.DepthMM
		}
	}
	pickupLayer := Layer{
		Name:    LayerPickupRoutes,
		Face:    FaceTop,
		DepthMM: maxPickupDepth,
		Routes:  pickupRoutes,
	}

	// 4. BRIDGE, TREM_BLOCK_ROUTE, TREM_SPRING_CAVITY, BACK_PLATE, STRING_FERRULE
	bridgeCenter := normalized.Bridge.Center
	if normalized.Bridge.RouteCenter != nil {
		bridgeCenter = *normalized.Bridge.RouteCenter
	}
	isTrem := isTremoloBridge(normalized.Bridge.Type)
	var bridgeRoutes []Route
	bridgeLayerDepth := normalized.Bridge.RouteDepthMM
	if normalized.Bridge.LengthMM > 0 && normalized.Bridge.WidthMM > 0 {
		bridgePoly := RoundedRect(
			bridgeCenter,
			normalized.Bridge.LengthMM,
			normalized.Bridge.WidthMM,
			normalized.Bridge.CornerRadiusMM,
			normalized.Bridge.AngleDeg*math.Pi/180.0,
			4,
		)
		op := "reference"
		routeDepth := normalized.Bridge.RouteDepthMM
		through := routeDepth >= normalized.Body.ThicknessMM-1e-6 && routeDepth > 0
		if isTrem {
			// Tremolo through-block + rear spring cavity live on dedicated layers;
			// BRIDGE holds the top plate reference footprint unless an explicit
			// non-through recess was requested.
			if through {
				op = "reference"
				routeDepth = 0
				through = false
				bridgeLayerDepth = 0
			} else if routeDepth > 0 {
				op = "pocket"
			}
		} else if routeDepth > 0 {
			op = "pocket"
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
	}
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

	var tremBlockRoutes []Route
	var tremBlockDepth float64
	var tremSpringRoutes []Route
	var tremSpringHoles []Hole
	var tremSpringDepth float64
	var backPlateRoutes []Route
	var backPlateHoles []Hole
	var backPlateDepth float64
	if isTrem {
		blockCenter := Point{X: normalized.Bridge.Center.X - 6.0, Y: 0}
		if normalized.Bridge.RouteCenter != nil {
			blockCenter = *normalized.Bridge.RouteCenter
		}
		blockLenX := 22.0
		if normalized.Bridge.Type == "floyd_rose_recessed" {
			blockLenX = 29.6 // Floyd Rose thru-block slot 29.6 mm (1.165")
		}
		tremBlockDepth = normalized.Body.ThicknessMM
		tremBlockRoutes = append(tremBlockRoutes, Route{
			Name:      "trem-block-route",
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
			Operation: "pocket",
		})
		if normalized.Bridge.Type == "floyd_rose_recessed" {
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
				Operation: "pocket",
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
			Operation: "plate",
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

	// 5. SWITCH_CAVITY (separate switch pocket, placed on front or rear face matching access)
	cavityFace := FaceTop
	if normalized.ControlCavity.Access == "rear" {
		cavityFace = FaceBack
	}
	separateSwitch := switchIsSeparate(normalized.Knobs, normalized.Switch)
	cavityDepth := normalized.ControlCavity.DepthMM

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
			Name:      "switch-cavity",
			Points:    CirclePolygon(sw.Center, switchCavityMM/2, 36),
			Closed:    true,
			DepthMM:   switchLayerDepth,
			Face:      cavityFace,
			Operation: "pocket",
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
				Name:      "switch-slot",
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

	// 6. CONTROL_CAVITY & CONTROL_PLATE
	neighborLayers := []Layer{
		neckPocketLayer,
		pickupLayer,
		switchLayer,
		bridgeLayer,
		tremBlockLayer,
		tremSpringLayer,
		backPlateLayer,
	}
	var cavityRoutes []Route
	var mainCavityPoly []Point
	if len(normalized.ControlCavity.Polygon) >= 3 {
		mainCavityPoly = make([]Point, len(normalized.ControlCavity.Polygon))
		copy(mainCavityPoly, normalized.ControlCavity.Polygon)
	} else if len(normalized.Knobs) > 0 {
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
	} else if normalized.ControlCavity.LengthMM > 0 && normalized.ControlCavity.WidthMM > 0 {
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
			Name:      "control-cavity",
			Points:    mainCavityPoly,
			Closed:    true,
			DepthMM:   cavityDepth,
			Face:      cavityFace,
			Operation: "pocket",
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
			Name:      "switch-slot",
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

	var controlPlateRoutes []Route
	var controlPlateHoles []Hole
	var controlPlateDepth float64
	if cavityFace == FaceBack && len(mainCavityPoly) >= 3 {
		controlPlateDepth = 2.5
		if platePoly, plateErr := OffsetPolygon(mainCavityPoly, 8.0); plateErr == nil {
			controlPlateRoutes = append(controlPlateRoutes, Route{
				Name:      "control-plate",
				Points:    platePoly,
				Closed:    true,
				DepthMM:   controlPlateDepth,
				Face:      FaceBack,
				Operation: "plate",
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
		if sw := normalized.Switch; sw != nil && separateSwitch {
			swPlateR := switchCavityMM/2 + 6.0
			controlPlateRoutes = append(controlPlateRoutes, Route{
				Name:      "switch-plate",
				Points:    CirclePolygon(sw.Center, swPlateR, 36),
				Closed:    true,
				DepthMM:   controlPlateDepth,
				Face:      FaceBack,
				Operation: "plate",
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

	// 7. HOLES
	var holes []Hole
	for i, pt := range normalized.Neck.Pocket.MountingHoles {
		holes = append(holes, Hole{
			Name:       fmt.Sprintf("neck-bolt-%d", i+1),
			Center:     pt,
			DiameterMM: 4.5,
			DepthMM:    normalized.Body.ThicknessMM,
			Through:    true,
			Face:       FaceTop,
		})
	}
	for _, bh := range normalized.Bridge.Holes {
		depth := bh.DepthMM
		if bh.Through || depth <= 0 {
			depth = normalized.Body.ThicknessMM
		}
		holes = append(holes, Hole{
			Name:       bh.Name,
			Center:     bh.Center,
			DiameterMM: bh.DiameterMM,
			DepthMM:    depth,
			Through:    bh.Through,
			Face:       FaceTop,
		})
	}
	for _, k := range normalized.Knobs {
		knobDepth := normalized.Body.ThicknessMM
		knobThrough := true
		if cavityFace == FaceTop {
			// Front-routed controls mount to the pickguard/top plate; no pot holes go through the body.
			knobDepth = 0
			knobThrough = false
		}
		holes = append(holes, Hole{
			Name:       fmt.Sprintf("knob-%s", k.Name),
			Center:     k.Center,
			DiameterMM: k.HoleDiameterMM,
			DepthMM:    knobDepth,
			Through:    knobThrough,
			Face:       FaceTop,
		})
	}
	if sw := normalized.Switch; sw != nil && sw.HoleDiameterMM > 0 {
		swDepth := sw.DepthMM
		if swDepth <= 0 {
			swDepth = normalized.Body.ThicknessMM
		}
		swThrough := swDepth >= normalized.Body.ThicknessMM-1e-6
		if cavityFace == FaceTop {
			// Front-routed switches mount to the pickguard/top plate without body through-bores.
			swDepth = 0
			swThrough = false
		} else if cavityFace == FaceBack {
			swDepth = normalized.Body.ThicknessMM
			swThrough = true
		}
		holes = append(holes, Hole{
			Name:       "switch-hole",
			Center:     sw.Center,
			DiameterMM: sw.HoleDiameterMM,
			DepthMM:    swDepth,
			Through:    swThrough,
			Face:       FaceTop,
		})
	}
	var holeLines []Line
	if j := normalized.Jack; j != nil && j.DiameterMM > 0 {
		jDepth := j.DepthMM
		if jDepth <= 0 {
			jDepth = 35.0
		}
		if j.Type == "edge" {
			edgePt, inward, tang := ClosestOutlinePointAndInwardNormal(j.Center, flattened)
			holes = append(holes, Hole{
				Name:       "jack-edge-marker",
				Center:     edgePt,
				DiameterMM: 4.0,
				DepthMM:    jDepth,
				Face:       FaceTop,
				EdgeMarker: true,
			})
			halfBore := j.DiameterMM / 2
			holeLines = append(holeLines,
				Line{
					Name:    "jack-edge-axis",
					Start:   Point{X: edgePt.X - 8.0*inward.X, Y: edgePt.Y - 8.0*inward.Y},
					End:     Point{X: edgePt.X + jDepth*inward.X, Y: edgePt.Y + jDepth*inward.Y},
					DepthMM: jDepth,
					Face:    FaceTop,
				},
				Line{
					Name:    "jack-edge-entry",
					Start:   Point{X: edgePt.X - halfBore*tang.X, Y: edgePt.Y - halfBore*tang.Y},
					End:     Point{X: edgePt.X + halfBore*tang.X, Y: edgePt.Y + halfBore*tang.Y},
					DepthMM: jDepth,
					Face:    FaceTop,
				},
			)
		} else {
			holes = append(holes, Hole{
				Name:       "jack-face",
				Center:     j.Center,
				DiameterMM: j.DiameterMM,
				DepthMM:    jDepth,
				Through:    jDepth >= normalized.Body.ThicknessMM-1e-6,
				Face:       FaceTop,
			})
		}
	}
	holesLayer := Layer{
		Name:    LayerHoles,
		Face:    FaceTop,
		DepthMM: normalized.Body.ThicknessMM,
		Holes:   holes,
		Lines:   holeLines,
	}

	// 8. FRET_SLOTS
	fretLines := make([]Line, 0, len(fretboard.Slots)+1)
	fretLines = append(fretLines, Line{
		Name:    "nut-slot",
		Start:   fretboard.NutBass,
		End:     fretboard.NutTreble,
		DepthMM: normalized.Neck.FretSlotDepthMM,
		Face:    FaceTop,
	})
	for _, slot := range fretboard.Slots {
		fretLines = append(fretLines, Line{
			Name:    fmt.Sprintf("fret-%d", slot.Number),
			Start:   slot.Bass,
			End:     slot.Treble,
			DepthMM: normalized.Neck.FretSlotDepthMM,
			Face:    FaceTop,
		})
	}
	fretLayer := Layer{
		Name:    LayerFretSlots,
		Face:    FaceTop,
		DepthMM: normalized.Neck.FretSlotDepthMM,
		Routes: []Route{
			{
				Name:      "fretboard-outline",
				Points:    fretboard.Outline,
				Closed:    true,
				DepthMM:   0,
				Face:      FaceTop,
				Operation: "reference",
			},
		},
		Lines: fretLines,
	}

	// 9. DATUM
	datumOrigin := computeDatumOrigin(datum, normalized, fretboard)
	datumLayer := Layer{
		Name:    LayerDatum,
		Face:    FaceTop,
		DepthMM: 0,
		Lines: []Line{
			{
				Name:    "datum-cross-x",
				Start:   Point{X: datumOrigin.X - 6.0, Y: datumOrigin.Y},
				End:     Point{X: datumOrigin.X + 6.0, Y: datumOrigin.Y},
				DepthMM: 0,
				Face:    FaceTop,
			},
			{
				Name:    "datum-cross-y",
				Start:   Point{X: datumOrigin.X, Y: datumOrigin.Y - 6.0},
				End:     Point{X: datumOrigin.X, Y: datumOrigin.Y + 6.0},
				DepthMM: 0,
				Face:    FaceTop,
			},
		},
		Holes: []Hole{
			{
				Name:       "datum-origin",
				Center:     datumOrigin,
				DiameterMM: 4.0,
				DepthMM:    0,
				Face:       FaceTop,
			},
		},
	}

	// 10. CENTERLINE
	clMinX := math.Min(bodyBounds.MinX, math.Min(fretboard.BridgeBass.X, fretboard.BridgeTreble.X)) - 15.0
	clMaxX := math.Max(bodyBounds.MaxX, math.Max(fretboard.NutBass.X, fretboard.NutTreble.X)) + 15.0
	centerlineLayer := Layer{
		Name:    LayerCenterline,
		Face:    FaceTop,
		DepthMM: 0,
		Lines: []Line{
			{
				Name:    "centerline",
				Start:   Point{X: clMinX, Y: 0},
				End:     Point{X: clMaxX, Y: 0},
				DepthMM: 0,
				Face:    FaceTop,
			},
		},
	}

	// 11. TEXT
	scaleDesc := fmt.Sprintf("%.1f mm", normalized.Neck.Scale.CenterScaleMM())
	if normalized.Neck.Scale.IsMultiscale() {
		scaleDesc = fmt.Sprintf("%.1f-%.1f mm (P%.0f)",
			normalized.Neck.Scale.EffectiveTrebleMM(),
			normalized.Neck.Scale.EffectiveBassMM(),
			normalized.Neck.Scale.PerpendicularFret)
	}
	textYTop := bodyBounds.MinY - 12.0
	textLayer := Layer{
		Name:    LayerText,
		Face:    FaceTop,
		DepthMM: 0,
		Texts: []TextItem{
			{
				Text:     fmt.Sprintf("%s | %d-str | %d frets | Scale %s", normalized.Name, normalized.Strings, normalized.Neck.FretCount, scaleDesc),
				Pos:      Point{X: bodyBounds.MinX, Y: textYTop},
				HeightMM: 5.0,
				Anchor:   "start",
			},
			{
				Text:     fmt.Sprintf("Body %.1f x %.1f x %.1f mm | Nut %.1f mm", bodyBounds.Width(), bodyBounds.Height(), normalized.Body.ThicknessMM, normalized.Neck.NutWidthMM),
				Pos:      Point{X: bodyBounds.MinX, Y: textYTop - 8.0},
				HeightMM: 4.0,
				Anchor:   "start",
			},
		},
	}

	layers := []Layer{
		outlineLayer,
		neckPocketLayer,
		pickupLayer,
		cavityLayer,
		controlPlateLayer,
		switchLayer,
		bridgeLayer,
		tremBlockLayer,
		tremSpringLayer,
		backPlateLayer,
		ferruleLayer,
		holesLayer,
		fretLayer,
		datumLayer,
		centerlineLayer,
		textLayer,
	}

	if err := validateStandardsHardErrors(normalized, fretboard); err != nil {
		return Plan{}, err
	}
	if err := validateRoutesInsideOutline(layers, flattened, normalized.Body.Shape, edgeMarginMM); err != nil {
		return Plan{}, err
	}
	if err := validateRouteWebs(layers, normalized.Body.ThicknessMM, normalized.Body.Shape, routeWebMM, floorMM); err != nil {
		return Plan{}, err
	}
	warnings := collectPlanWarnings(normalized, layers, flattened, bitDiameterMM)

	totalBounds := emptyBounds()
	for _, l := range layers {
		for _, r := range l.Routes {
			for _, pt := range r.Points {
				totalBounds.Expand(pt)
			}
		}
		for _, ln := range l.Lines {
			totalBounds.Expand(ln.Start)
			totalBounds.Expand(ln.End)
		}
		for _, h := range l.Holes {
			rad := h.DiameterMM / 2
			totalBounds.Expand(Point{X: h.Center.X - rad, Y: h.Center.Y - rad})
			totalBounds.Expand(Point{X: h.Center.X + rad, Y: h.Center.Y + rad})
		}
		for _, txt := range l.Texts {
			totalBounds.Expand(txt.Pos)
		}
	}

	return Plan{
		Spec:        normalized,
		Datum:       datum,
		DatumOrigin: datumOrigin,
		Bounds:      totalBounds,
		BodyBounds:  bodyBounds,
		BodyAreaMM2: bodyArea,
		BodyOutline: flattened,
		Fretboard:   fretboard,
		Layers:      layers,
		Warnings:    warnings,
	}, nil
}

func applySpecDefaults(s Spec) Spec {
	s = ApplyStylePreset(s)
	if s.Name == "" {
		s.Name = "Custom Electric Guitar"
	}
	if s.Handedness == "" {
		s.Handedness = "right"
	}
	if s.Strings <= 0 {
		s.Strings = 6
	}
	if s.Body.Shape == "" {
		s.Body.Shape = "custom"
	}
	if s.Body.OutlineMode == "" {
		s.Body.OutlineMode = "spline"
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
	if s.ControlCavity.Access == "" {
		switch s.ControlCavity.Side {
		case "top", "front":
			s.ControlCavity.Access = "front"
		case "rear", "back":
			s.ControlCavity.Access = "rear"
		default:
			if s.Body.Shape == "st" || s.Body.Shape == "te" {
				s.ControlCavity.Access = "front"
			} else {
				s.ControlCavity.Access = "rear"
			}
		}
	}
	if s.ControlCavity.Side == "" {
		if s.ControlCavity.Access == "front" {
			s.ControlCavity.Side = "top"
		} else {
			s.ControlCavity.Side = "rear"
		}
	}
	for i := range s.Knobs {
		if s.Knobs[i].HoleDiameterMM <= 0 {
			s.Knobs[i].HoleDiameterMM = 9.5
		}
	}
	if s.Jack != nil {
		if s.Jack.Type == "" || s.Jack.Type == "top" {
			s.Jack.Type = "face"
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
	fail := func(msg string, a ...any) error {
		return &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf(msg, a...),
			Err:  ErrInvalidSpec,
		}
	}
	edgeMargin = opts.EdgeMarginMM
	if edgeMargin == 0 {
		edgeMargin = DefaultEdgeMarginMM
	}
	if math.IsNaN(edgeMargin) || math.IsInf(edgeMargin, 0) || edgeMargin < 0 {
		return 0, 0, 0, 0, 0, 0, "", fail("Options.EdgeMarginMM %v mm is below the 0.00 mm minimum limit; set EdgeMarginMM >= 0 mm.", edgeMargin)
	}

	routeWeb = opts.RouteWebMM
	if routeWeb == 0 {
		routeWeb = DefaultRouteWebMM
	}
	if math.IsNaN(routeWeb) || math.IsInf(routeWeb, 0) || routeWeb < 0 {
		return 0, 0, 0, 0, 0, 0, "", fail("Options.RouteWebMM %v mm is below the 0.00 mm minimum limit; set RouteWebMM >= 0 mm.", routeWeb)
	}

	floorMM = opts.FloorMM
	if floorMM == 0 {
		floorMM = DefaultFloorMM
	}
	if math.IsNaN(floorMM) || math.IsInf(floorMM, 0) || floorMM < 0 {
		return 0, 0, 0, 0, 0, 0, "", fail("Options.FloorMM %v mm is below the 0.00 mm minimum limit; set FloorMM >= 0 mm.", floorMM)
	}

	potClearance = opts.PotClearanceMM
	if potClearance == 0 {
		potClearance = DefaultPotClearanceMM
	}
	if math.IsNaN(potClearance) || math.IsInf(potClearance, 0) || potClearance < 0 {
		return 0, 0, 0, 0, 0, 0, "", fail("Options.PotClearanceMM %v mm is below the 0.00 mm minimum limit; set PotClearanceMM >= 0 mm.", potClearance)
	}

	switchCavity = opts.SwitchCavityMM
	if switchCavity == 0 {
		switchCavity = DefaultSwitchCavityMM
	}
	if math.IsNaN(switchCavity) || math.IsInf(switchCavity, 0) || switchCavity <= 0 {
		return 0, 0, 0, 0, 0, 0, "", fail("Options.SwitchCavityMM %v mm is at or below the 0.00 mm limit; set SwitchCavityMM > 0 mm.", switchCavity)
	}

	bitDiameter = opts.BitDiameterMM
	if bitDiameter == 0 {
		bitDiameter = DefaultBitDiameterMM
	}
	if math.IsNaN(bitDiameter) || math.IsInf(bitDiameter, 0) || bitDiameter <= 0 {
		return 0, 0, 0, 0, 0, 0, "", fail("Options.BitDiameterMM %v mm is at or below the 0.00 mm limit; set BitDiameterMM > 0 mm.", bitDiameter)
	}

	datum = strings.ToLower(strings.TrimSpace(opts.Datum))
	if datum == "" {
		datum = DatumCenterlineBridge
	}
	switch datum {
	case DatumCenterlineBridge, DatumCenterlineNut, DatumNeckPocket:
	default:
		return 0, 0, 0, 0, 0, 0, "", &ValidationError{
			Code:    CodeInvalidSpec,
			Element: "Options.Datum",
			Msg: fmt.Sprintf("Options.Datum %q is invalid (allowed: %q, %q, %q); set Datum to one of the supported zero-datum modes.",
				opts.Datum, DatumCenterlineBridge, DatumCenterlineNut, DatumNeckPocket),
			Err: ErrInvalidSpec,
		}
	}

	return edgeMargin, routeWeb, floorMM, potClearance, switchCavity, bitDiameter, datum, nil
}

func isTremoloBridge(bridgeType string) bool {
	switch bridgeType {
	case "trem", "trem_2point", "vintage_trem", "tremolo", "floyd_rose_recessed":
		return true
	default:
		return false
	}
}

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
	makeHull := func(clearance float64) []Point {
		disks := make([]ControlDisk, 0, len(knobs)+2)
		for _, k := range knobs {
			holeR := k.HoleDiameterMM / 2
			if holeR <= 0 {
				holeR = 4.75
			}
			disks = append(disks, ControlDisk{
				Center:   k.Center,
				RadiusMM: holeR + clearance,
			})
		}
		if sw != nil && !separateSwitch {
			disks = append(disks, switchControlDisks(sw, clearance)...)
		}
		return ConvexHullOfDisks(disks, 36)
	}

	initial := makeHull(potClearanceMM)

	type neighborInfo struct {
		layer string
		route Route
	}
	var active []neighborInfo
	for _, nl := range neighbors {
		for _, r := range nl.Routes {
			if !r.Closed || len(r.Points) < 3 || r.DepthMM <= 0 || r.Operation == "reference" || r.Operation == "wire-channel" {
				continue
			}
			active = append(active, neighborInfo{layer: nl.Name, route: r})
		}
	}

	holesFitInside := func(poly []Point) bool {
		for _, k := range knobs {
			r := k.HoleDiameterMM / 2
			if r <= 0 {
				r = 4.75
			}
			in, clr := CircleClearanceToOutline(k.Center, r, poly)
			if !in || clr < 0.25 {
				return false
			}
		}
		if sw != nil && !separateSwitch {
			if sw.SlotLengthMM > 0 {
				ang := sw.AngleDeg * math.Pi / 180.0
				hl := sw.SlotLengthMM / 2
				for _, sgn := range []float64{-1, 1} {
					pt := Point{X: sw.Center.X + sgn*hl*math.Cos(ang), Y: sw.Center.Y + sgn*hl*math.Sin(ang)}
					in, clr := CircleClearanceToOutline(pt, math.Max(sw.SlotWidthMM/2, 1.0), poly)
					if !in || clr < 0.25 {
						return false
					}
				}
			} else if sw.HoleDiameterMM > 0 {
				in, clr := CircleClearanceToOutline(sw.Center, sw.HoleDiameterMM/2, poly)
				if !in || clr < 0.25 {
					return false
				}
			}
		}
		return true
	}

	candidateOK := func(poly []Point) bool {
		in, edgeClr := PolygonClearanceToOutline(poly, outline)
		if !in || edgeClr < edgeMarginMM-1e-6 {
			return false
		}
		if !holesFitInside(poly) {
			return false
		}
		var platePoly []Point
		if cavityFace == FaceBack {
			if p, err := OffsetPolygon(poly, 8.0); err == nil {
				pIn, pEdge := PolygonClearanceToOutline(p, outline)
				if !pIn || pEdge < edgeMarginMM-1e-6 {
					return false
				}
				platePoly = p
			}
		}

		for _, nb := range active {
			sharesSameFace := (nb.route.Face == cavityFace) || nb.route.Through
			gap := PolygonDistance(poly, nb.route.Points)
			if sharesSameFace {
				if gap < routeWebMM-1e-6 {
					return false
				}
			} else if gap == 0 && !nb.route.Through {
				if bodyThickness-cavityDepth-nb.route.DepthMM < floorMM-1e-6 {
					return false
				}
			}
			if len(platePoly) >= 3 && (nb.route.Face == FaceBack || nb.route.Through) {
				if PolygonDistance(platePoly, nb.route.Points) < routeWebMM-1e-6 {
					return false
				}
			}
		}
		return true
	}

	if candidateOK(initial) {
		return initial
	}

	// Step 1: reduce pot clearance down to MinPotClearanceMM (4 mm).
	minClr := math.Min(potClearanceMM, MinPotClearanceMM)
	for clr := math.Floor(potClearanceMM) - 1.0; clr >= minClr; clr -= 1.0 {
		cand := makeHull(clr)
		if candidateOK(cand) {
			return cand
		}
	}

	// Step 2: slight rotation and repulsion shift away from closest violating neighbor.
	anglesDeg := []float64{0, -2, 2, -4, 4, -6, 6, -8, 8}
	for clr := math.Min(potClearanceMM, 6.0); clr >= minClr; clr -= 1.0 {
		base := makeHull(clr)
		cent := PolygonBounds(base).Center()

		var repX, repY float64
		bestGap := math.Inf(1)
		for _, nb := range active {
			if (nb.route.Face == cavityFace) || nb.route.Through {
				if g := PolygonDistance(base, nb.route.Points); g < routeWebMM && g < bestGap {
					bestGap = g
					nbCent := PolygonBounds(nb.route.Points).Center()
					dx, dy := cent.X-nbCent.X, cent.Y-nbCent.Y
					if l := math.Hypot(dx, dy); l > 0 {
						repX, repY = dx/l, dy/l
					}
				}
			}
		}

		for _, shift := range []float64{0, 1.5, 3.0, 4.5} {
			for _, ang := range anglesDeg {
				cand := RotatePolygon(base, cent, ang*math.Pi/180.0)
				if shift > 0 && (repX != 0 || repY != 0) {
					cand = TranslatePolygon(cand, shift*repX, shift*repY)
				}
				if candidateOK(cand) {
					return cand
				}
			}
		}
	}

	return initial
}

type structuralRoute struct {
	Layer   string
	Name    string
	Face    string
	DepthMM float64
	Through bool
	Points  []Point
}

func sameRouteAssembly(a, b structuralRoute) bool {
	isTremPart := func(name string) bool {
		return name == "trem-block-route" || name == "trem-spring-cavity" || name == "trem-block-pocket" || name == "back-plate"
	}
	if isTremPart(a.Name) && isTremPart(b.Name) {
		return true
	}
	pair := func(x, y string) bool {
		return (a.Name == x && b.Name == y) || (a.Name == y && b.Name == x)
	}
	if pair("control-cavity", "control-plate") ||
		pair("switch-cavity", "switch-plate") {
		return true
	}
	if a.Name == "switch-slot" && (b.Name == "control-cavity" || b.Name == "switch-cavity" || b.Name == "control-plate" || b.Name == "switch-plate") {
		return true
	}
	if b.Name == "switch-slot" && (a.Name == "control-cavity" || a.Name == "switch-cavity" || a.Name == "control-plate" || a.Name == "switch-plate") {
		return true
	}
	return false
}

func validateRouteWebs(layers []Layer, bodyThicknessMM float64, bodyShape string, routeWebMM, floorMM float64) error {
	const eps = 1e-6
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
			if !r.Closed || len(r.Points) < 3 || r.DepthMM <= 0 || r.Operation == "reference" || r.Operation == "wire-channel" {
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

	for i := 0; i < len(routes); i++ {
		for j := i + 1; j < len(routes); j++ {
			a, b := routes[i], routes[j]
			if sameRouteAssembly(a, b) {
				continue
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
				continue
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
	const eps = 1e-6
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
	}
	return nil
}

func validateSpecParams(s Spec) error {
	fail := func(msg string, a ...any) error {
		return &ValidationError{
			Code:      CodeInvalidSpec,
			BodyShape: s.Body.Shape,
			Msg:       fmt.Sprintf(msg, a...),
			Err:       ErrInvalidSpec,
		}
	}
	if s.Handedness != "right" && s.Handedness != "left" {
		return fail("Spec.Handedness %q is outside right/left allowed values; set Handedness to \"right\" or \"left\".", s.Handedness)
	}
	if s.Strings < 4 || s.Strings > 12 {
		return fail("Spec.Strings count %d is outside the 4..12 string limit; set Strings between 4 and 12.", s.Strings)
	}
	if s.Body.OutlineMode != "spline" && s.Body.OutlineMode != "polygon" {
		return fail("Body.OutlineMode %q is outside spline/polygon allowed modes; set OutlineMode to \"spline\" or \"polygon\".", s.Body.OutlineMode)
	}
	if math.IsNaN(s.Body.ThicknessMM) || math.IsInf(s.Body.ThicknessMM, 0) || s.Body.ThicknessMM < 20 || s.Body.ThicknessMM > 100 {
		return fail("Body.ThicknessMM %.2f mm is outside the 20.00..100.00 mm limit; set ThicknessMM within 20..100 mm.", s.Body.ThicknessMM)
	}
	if s.Neck.Pocket.LengthMM <= 0 || s.Neck.Pocket.WidthMM <= 0 {
		return fail("neck-pocket size %.2f x %.2f mm is at or below the 0.00 mm minimum limit; set positive LengthMM and WidthMM.", s.Neck.Pocket.LengthMM, s.Neck.Pocket.WidthMM)
	}
	if s.Neck.Pocket.DepthMM <= 0 || s.Neck.Pocket.DepthMM > s.Body.ThicknessMM {
		return fail("neck-pocket depth %.2f mm is outside the 0.00..%.2f mm body-thickness limit; set DepthMM within (0..ThicknessMM].", s.Neck.Pocket.DepthMM, s.Body.ThicknessMM)
	}
	if s.Bridge.RouteDepthMM < 0 || s.Bridge.RouteDepthMM > s.Body.ThicknessMM {
		return fail("bridge-%s route depth %.2f mm is outside the 0.00..%.2f mm body-thickness limit; set RouteDepthMM within 0..ThicknessMM.", s.Bridge.Type, s.Bridge.RouteDepthMM, s.Body.ThicknessMM)
	}
	for i, pu := range s.Pickups {
		if pu.LengthMM <= 0 || pu.WidthMM <= 0 {
			return fail("pickup %d (%s) size %.2f x %.2f mm is at or below the 0.00 mm minimum limit; set positive LengthMM and WidthMM.", i+1, pu.Slot, pu.LengthMM, pu.WidthMM)
		}
		if pu.DepthMM <= 0 || pu.DepthMM > s.Body.ThicknessMM {
			return fail("pickup-%s-%s depth %.2f mm is outside the 0.00..%.2f mm body-thickness limit; set DepthMM within (0..ThicknessMM].", pu.Slot, pu.Type, pu.DepthMM, s.Body.ThicknessMM)
		}
	}
	if s.ControlCavity.Access != "front" && s.ControlCavity.Access != "rear" {
		return fail("control-cavity access %q is outside front/rear allowed modes; set Access to \"front\" or \"rear\".", s.ControlCavity.Access)
	}
	if s.ControlCavity.DepthMM < 0 || s.ControlCavity.DepthMM > s.Body.ThicknessMM {
		return fail("control-cavity depth %.2f mm is outside the 0.00..%.2f mm body-thickness limit; set DepthMM within 0..ThicknessMM.", s.ControlCavity.DepthMM, s.Body.ThicknessMM)
	}
	if s.Jack != nil && s.Jack.Type != "face" && s.Jack.Type != "edge" {
		return fail("jack type %q is outside face/edge allowed modes; set Jack.Type to \"face\" or \"edge\".", s.Jack.Type)
	}
	return nil
}

func minRequiredPickupDepth(pu PickupSpec) float64 {
	if pu.HeightMM > 0 {
		return pu.HeightMM
	}
	switch pu.Type {
	case "p90_stack":
		return 24.13 // Seymour Duncan P90 Stack 0.95"
	case "charlie_christian":
		return 23.5 // Lollar Charlie Christian .925"
	case "humbucker_jj_neck":
		return 23.4 // JJ's neck humbucker
	case "humbucker_jj_bridge":
		return 22.4 // JJ's bridge humbucker
	case "p90_kinman":
		return 21.0 // Kinman noiseless P90 min
	case "single":
		return 15.9 // vintage Strat 5/8" (15.9..19.04 emits shallow warning)
	default:
		return 19.05 // Warmoth modern 3/4" standard
	}
}

func validateStandardsHardErrors(s Spec, fb FretboardLayout) error {
	// 1. Insufficient body thickness for recessed Floyd Rose.
	if s.Bridge.Type == "floyd_rose_recessed" {
		if s.Body.ThicknessMM < 40.0 {
			return &ValidationError{
				Code:      CodeFloydBodyTooThin,
				Layer:     LayerBridge,
				Element:   "bridge-floyd_rose_recessed",
				BodyShape: s.Body.Shape,
				GapMM:     s.Body.ThicknessMM,
				Msg:       fmt.Sprintf("bridge-floyd_rose_recessed body thickness %.2f mm is below the 40.00 mm minimum limit; increase Body.ThicknessMM to at least 40.00 mm.", s.Body.ThicknessMM),
				Err:       ErrFloydBodyTooThin,
			}
		}
		blockLen := s.Bridge.TremBlockLengthMM
		if blockLen <= 0 {
			blockLen = 37.0
		}
		if s.Body.ThicknessMM-blockLen <= 0 {
			return &ValidationError{
				Code:      CodeFloydBodyTooThin,
				Layer:     LayerTremBlockRoute,
				Element:   "trem-block-route",
				BodyShape: s.Body.Shape,
				GapMM:     s.Body.ThicknessMM - blockLen,
				Msg:       fmt.Sprintf("trem-block-route %.2f mm Floyd Rose block leaves %.2f mm clearance on %.2f mm body (above 0.00 mm limit required); use a thicker body or shorter block.", blockLen, s.Body.ThicknessMM-blockLen, s.Body.ThicknessMM),
				Err:       ErrFloydBodyTooThin,
			}
		}
	}

	// 3. Pickup cavity shallower than selected pickup.
	for _, pu := range s.Pickups {
		req := minRequiredPickupDepth(pu)
		if pu.DepthMM < req-1e-6 {
			return &ValidationError{
				Code:      CodePickupTooShallow,
				Layer:     LayerPickupRoutes,
				Element:   fmt.Sprintf("pickup-%s-%s", pu.Slot, pu.Type),
				BodyShape: s.Body.Shape,
				GapMM:     pu.DepthMM - req,
				Msg: fmt.Sprintf("pickup-%s-%s cavity depth %.2f mm is below the %.2f mm minimum depth limit; increase DepthMM to at least %.2f mm.",
					pu.Slot, pu.Type, pu.DepthMM, req, req),
				Err: ErrPickupTooShallow,
			}
		}
	}

	// 4. Incompatible neck heel and pocket geometry.
	if s.Neck.HeelShape == "squared" && s.Neck.Pocket.HeelShape == "rounded" {
		return &ValidationError{
			Code:      CodeIncompatibleNeckHeel,
			Layer:     LayerNeckPocket,
			Element:   "neck-pocket",
			BodyShape: s.Body.Shape,
			Msg:       "neck-pocket rounded heel profile provides 0.00 mm corner fit for a squared neck heel (matching heel radius required); change Pocket.HeelShape to squared or Neck.HeelShape to rounded.",
			Err:       ErrIncompatibleNeckHeel,
		}
	}

	// 5. Scale-length / body-bridge scale mismatch.
	if s.Neck.BodyScaleMM > 0 && !s.Neck.ConversionNeck {
		if diff := math.Abs(s.Neck.Scale.CenterScaleMM() - s.Neck.BodyScaleMM); diff > 1.0 {
			return &ValidationError{
				Code:      CodeScaleMismatch,
				Layer:     LayerFretSlots,
				Element:   "fretboard-outline",
				BodyShape: s.Body.Shape,
				GapMM:     diff,
				Msg: fmt.Sprintf("fretboard-outline scale %.2f mm differs from body bridge scale %.2f mm by %.2f mm, exceeding the 1.00 mm limit; match scales or set ConversionNeck.",
					s.Neck.Scale.CenterScaleMM(), s.Neck.BodyScaleMM, diff),
				Err: ErrScaleMismatch,
			}
		}
	}

	// 6. Pickguard bridge P90 vs. Volume 1 pot collision.
	if s.Body.Shape == "st" || s.Body.Shape == "te" || s.Style == "s" || s.Style == "t" {
		hasBridgeP90Pickguard := false
		for _, pu := range s.Pickups {
			if pu.Slot == "bridge" && (pu.MountType == "" || pu.MountType == "pickguard") &&
				strings.HasPrefix(strings.ToLower(pu.Type), "p90") {
				hasBridgeP90Pickguard = true
				break
			}
		}
		if hasBridgeP90Pickguard {
			for _, k := range s.Knobs {
				kn := strings.ToLower(k.Name)
				if kn == "volume" || kn == "volume1" || kn == "volume-1" || kn == "vol1" {
					return &ValidationError{
						Code:      CodePickguardP90VolCollision,
						Layer:     LayerHoles,
						Element:   "knob-" + k.Name,
						BodyShape: s.Body.Shape,
						Msg:       fmt.Sprintf("knob-%s (%.2f mm bore) collides with pickguard bridge P90 cutout (0 pots permitted in Volume 1 limit on S/T layout); remove Volume 1 pot or use a non-P90 bridge pickup.", k.Name, k.HoleDiameterMM),
						Err:       ErrPickguardP90VolCollision,
					}
				}
			}
		}
	}

	// 7. Short-shaft pot incompatible with rear-routed wood cavity.
	if s.ControlCavity.Access == "rear" && s.ControlCavity.PotType == "short_shaft" {
		ceiling := s.Body.ThicknessMM - s.ControlCavity.DepthMM
		return &ValidationError{
			Code:      CodePotShaftTooShort,
			Layer:     LayerControlCavity,
			Element:   "control-cavity",
			BodyShape: s.Body.Shape,
			Msg:       fmt.Sprintf("control-cavity rear wood ceiling %.2f mm exceeds the 0.00 mm limit for short_shaft pickguard pots; switch PotType to standard or long_shaft or use front access.", ceiling),
			Err:       ErrPotShaftTooShort,
		}
	}

	// 8. Missing neck-angle specification on high-deck bridges.
	if s.Bridge.Type == "tune-o-matic" || s.Bridge.Type == "floyd_rose_non_recessed" {
		if s.Neck.Pocket.AngleDeg <= 0 && !s.Neck.Pocket.ShimOrBreakAngle {
			return &ValidationError{
				Code:      CodeMissingNeckAngle,
				Layer:     LayerNeckPocket,
				Element:   "neck-pocket",
				BodyShape: s.Body.Shape,
				Msg:       fmt.Sprintf("neck-pocket angle %.2f deg is at or below the 0.00 deg minimum limit for bridge-%s; set Pocket.AngleDeg > 0 deg or enable ShimOrBreakAngle.", s.Neck.Pocket.AngleDeg, s.Bridge.Type),
				Err:       ErrMissingNeckAngle,
			}
		}
	}

	// 9. Cumulative fret-slot tolerance drift <= 0.13 mm from nut datum.
	round3 := func(v float64) float64 { return math.Round(v*1000) / 1000 }
	bassMeasured := make([]float64, len(fb.Slots))
	trebleMeasured := make([]float64, len(fb.Slots))
	for i, slot := range fb.Slots {
		bassMeasured[i] = round3(slot.BassDistFromNutMM)
		trebleMeasured[i] = round3(slot.TrebleDistFromNutMM)
	}
	if err := ValidateFretPositions(fb.ScaleBassMM, bassMeasured); err != nil {
		return err
	}
	if s.Neck.Scale.IsMultiscale() {
		if err := ValidateFretPositions(fb.ScaleTrebleMM, trebleMeasured); err != nil {
			return err
		}
	}
	return nil
}

func fmtWarnMM(v float64) string {
	s := fmt.Sprintf("%.3f", v)
	if len(s) > 0 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	return s
}

func collectPlanWarnings(s Spec, layers []Layer, outline []Point, bitDiameterMM float64) []Warning {
	var out []Warning
	add := func(code, cat, elem, msg string) {
		out = append(out, Warning{Code: code, Category: cat, Element: elem, Msg: msg})
	}

	// Floyd Rose stock block clearance < 3.0 mm.
	if s.Bridge.Type == "floyd_rose_recessed" {
		blockLen := s.Bridge.TremBlockLengthMM
		if blockLen <= 0 {
			blockLen = 37.0
		}
		if clr := s.Body.ThicknessMM - blockLen; clr > 0 && clr < 3.0 {
			add("floyd_block_clearance", "inference", "trem-block-route",
				fmt.Sprintf("trem-block-route rear clearance %.2f mm is below the 3.00 mm recommended limit; increase Body.ThicknessMM or use a shorter block.", clr))
		}
	}

	// Rounded neck heel in squared pocket.
	if s.Neck.HeelShape == "rounded" && s.Neck.Pocket.HeelShape == "squared" {
		add("rounded_heel_in_squared_pocket", "geometry", "neck-pocket",
			fmt.Sprintf("neck-pocket squared T-style corners leave ~%.2f mm corner gaps against a rounded heel (0.00 mm gap limit); match heel shapes or hide with a 22-fret overhang.", s.Neck.Pocket.CornerRadiusMM))
	}

	// Pickup depth, direct-mount, and corner radius vs opts.BitDiameterMM.
	bitR := bitDiameterMM / 2
	checkCorner := func(elem string, cornerRadiusMM float64) {
		if cornerRadiusMM > 0 && cornerRadiusMM < bitR-1e-6 {
			add("corner_radius_vs_bit", "geometry", elem,
				fmt.Sprintf("%s inside corner radius %.2f mm is below the %s mm radius limit of the %s mm router bit; pre-drill corners or use a <= %s mm bit.",
					elem, cornerRadiusMM, fmtWarnMM(bitR), fmtWarnMM(bitDiameterMM), fmtWarnMM(cornerRadiusMM*2)))
		}
	}
	for _, pu := range s.Pickups {
		elem := fmt.Sprintf("pickup-%s-%s", pu.Slot, pu.Type)
		if pu.Type == "single" && pu.DepthMM < 19.05 {
			add("vintage_shallow_pickup", "hardware", elem,
				fmt.Sprintf("%s depth %.2f mm is below the 19.05 mm modern single-coil limit; check taller pickups and mounting screw length.", elem, pu.DepthMM))
		}
		if pu.MountType == "direct" {
			if strings.HasPrefix(strings.ToLower(pu.Type), "p90") {
				remFloor := s.Body.ThicknessMM - pu.DepthMM
				add("direct_mount_pickup", "hardware", elem,
					fmt.Sprintf("%s direct-mount center screws bear on %.2f mm remaining floor (0.00 mm pierce limit); verify screw length does not pierce the back.", elem, remFloor))
			} else {
				add("direct_mount_pickup", "hardware", elem,
					fmt.Sprintf("%s direct wood mount (%.2f mm depth, 19.05 mm standard height baseline) cannot adjust via guard screws; fit foam or wood shims as needed.", elem, pu.DepthMM))
			}
		}
		checkCorner(elem, pu.CornerRadiusMM)
	}

	// Check corner radius on neck pocket, explicit rectangular control cavity, and non-tremolo bridge pockets.
	checkCorner("neck-pocket", s.Neck.Pocket.CornerRadiusMM)
	if len(s.ControlCavity.Polygon) == 0 && len(s.Knobs) == 0 && s.ControlCavity.LengthMM > 0 {
		checkCorner("control-cavity", s.ControlCavity.CornerRadiusMM)
	}
	if !isTremoloBridge(s.Bridge.Type) && s.Bridge.RouteDepthMM > 0 {
		checkCorner("bridge-"+s.Bridge.Type, s.Bridge.CornerRadiusMM)
	}

	// pot ceiling >= 9.53 mm without long-shaft pots.
	if s.ControlCavity.Access == "rear" && s.ControlCavity.DepthMM > 0 {
		ceiling := s.Body.ThicknessMM - s.ControlCavity.DepthMM
		if ceiling >= 9.53 && s.ControlCavity.PotType != "long_shaft" {
			add("control_ceiling_thick_for_pot", "inference", "control-cavity",
				fmt.Sprintf("control-cavity wood ceiling %.2f mm meets or exceeds the 9.53 mm pot-thread limit; specify PotType \"long_shaft\" or counterbore pot seats.", ceiling))
		}
		minSafe := 4.76
		maxSafe := 6.35
		if s.Style == "sg" {
			minSafe = 4.0
		} else if s.ControlCavity.CarvedTop {
			minSafe = 1.59
		}
		if ceiling < minSafe || ceiling > maxSafe {
			add("control_ceiling_band", "geometry", "control-cavity",
				fmt.Sprintf("control-cavity wood ceiling %.2f mm is outside the %.2f..%.2f mm structural limit; adjust ControlCavity.DepthMM or Body.ThicknessMM.", ceiling, minSafe, maxSafe))
		}
	}

	// Thin T-style blank < 42 mm.
	if (s.Body.Shape == "te" || s.Style == "t") && s.Body.ThicknessMM < 42.0 {
		add("thin_t_blank", "geometry", "body-outline",
			fmt.Sprintf("body-outline thickness %.2f mm is below the 42.00 mm T-style limit; add a 5-8 mm top cap to a thin 35 mm blank.", s.Body.ThicknessMM))
	}

	// Back roundover vs control plate rabbet.
	if s.ControlCavity.Access == "rear" {
		if s.ControlCavity.CoverMaterial == "wood" && s.ControlCavity.CoverThicknessMM > 0 && s.ControlCavity.CoverThicknessMM < 3.18 {
			add("cover_plate_rabbet", "hardware", "control-plate",
				fmt.Sprintf("control-plate wooden cover %.2f mm is below the 3.18 mm minimum thickness limit; thicken CoverThicknessMM to at least 3.18 mm.", s.ControlCavity.CoverThicknessMM))
		}
		if s.ControlCavity.CoverThicknessMM > 0 && s.ControlCavity.RabbetDepthMM > 0 &&
			s.ControlCavity.RabbetDepthMM < s.ControlCavity.CoverThicknessMM+0.75 {
			extra := s.ControlCavity.RabbetDepthMM - s.ControlCavity.CoverThicknessMM
			add("cover_plate_rabbet", "hardware", "control-plate",
				fmt.Sprintf("control-plate rabbet %.2f mm adds %.2f mm over %.2f mm cover, below the 0.79 mm finish-allowance limit; deepen RabbetDepthMM by 0.79 mm.",
					s.ControlCavity.RabbetDepthMM, extra, s.ControlCavity.CoverThicknessMM))
		}
		if s.Body.BackRoundoverMM > 0 {
			for _, l := range layers {
				if l.Name == LayerControlPlate || l.Name == LayerBackPlate {
					for _, r := range l.Routes {
						limit := s.Body.BackRoundoverMM + 1.0
						if in, clr := PolygonClearanceToOutline(r.Points, outline); in && clr < limit {
							add("back_roundover_rabbet", "inference", r.Name,
								fmt.Sprintf("%s outline clearance %.2f mm is below the %.2f mm back-roundover margin limit; inset the plate or reduce BackRoundoverMM.", r.Name, clr, limit))
						}
					}
				}
			}
		}
	}

	// Stud/post spacing brand variance.
	switch s.Bridge.Type {
	case "tune-o-matic":
		add("stud_spacing_variance", "hardware", "bridge-tune-o-matic",
			"bridge-tune-o-matic post span ranges 73.82..73.99 mm (0.17 mm brand-variance limit); measure physical hardware and 6-32 vs M4 x 0.7 threads before drilling.")
	case "floyd_rose_recessed", "floyd_rose_non_recessed":
		add("stud_spacing_variance", "hardware", "bridge-"+s.Bridge.Type,
			fmt.Sprintf("bridge-%s stud span ranges 73.99..74.61 mm (0.62 mm brand-variance limit); measure physical Floyd Rose studs before drilling.", s.Bridge.Type))
	case "trem_2point":
		add("stud_spacing_variance", "hardware", "bridge-trem_2point",
			"bridge-trem_2point stud span ranges 54.50..55.90 mm (1.40 mm brand-variance limit); measure physical 2-point tremolo studs before drilling.")
	}

	// Oversize fret tang in narrow slot.
	if s.Neck.FretSlotWidthMM > 0 && s.Neck.FretTangWidthMM > s.Neck.FretSlotWidthMM {
		add("fret_tang_oversize", "hardware", "fret-1",
			fmt.Sprintf("fret-1 tang width %.2f mm exceeds the %.2f mm slot-kerf limit; test-fit fretwire or widen slots to prevent backbow.", s.Neck.FretTangWidthMM, s.Neck.FretSlotWidthMM))
	}

	// Fretboard overhang gap on 22-fret rear-routed S/T-style.
	if s.ControlCavity.Access == "rear" && s.Neck.FretCount == 22 && s.Neck.Pocket.DepthMM < 18.0 &&
		(s.Body.Shape == "st" || s.Body.Shape == "te" || s.Style == "s" || s.Style == "t") {
		add("fretboard_overhang_gap", "geometry", "neck-pocket",
			fmt.Sprintf("neck-pocket depth %.2f mm is below the 18.00 mm rear-rout overhang limit on 22-fret S/T bodies; deepen Pocket.DepthMM to 18.29 mm (720 Mod).", s.Neck.Pocket.DepthMM))
	}

	// Neutral trademark & reference advisory on factory silhouettes.
	if IsFactorySilhouette(s) {
		add("trademark_advisory", "trademark", "body-outline",
			"Body outline is close to a well-known factory shape; check trademark and trade-dress rules before selling guitars built from it.")
	}

	return out
}
