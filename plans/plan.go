package plans

import (
	"fmt"
	"math"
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
	Operation string  `json:"operation"`      // e.g. "profile", operationPocket, "slot", operationPlate, "through", operationReference, "wire-channel"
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

	flattened, err := flattenBodyOutline(normalized, opts)
	if err != nil {
		return Plan{}, err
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
				Operation: operationPocket,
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
			Operation: operationPocket,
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

	bridgeLayer, tremBlockLayer, tremSpringLayer, backPlateLayer, ferruleLayer := buildBridgeLayers(normalized, fretboard, floorMM)

	// 5. SWITCH_CAVITY (separate switch pocket, placed on front or rear face matching access)
	cavityFace := FaceTop
	if normalized.ControlCavity.Access == accessRear {
		cavityFace = FaceBack
	}
	separateSwitch := switchIsSeparate(normalized.Knobs, normalized.Switch)
	cavityDepth := normalized.ControlCavity.DepthMM

	switchLayer := makeSwitchLayer(normalized, cavityFace, separateSwitch, cavityDepth, switchCavityMM)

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
	cavityLayer, controlPlateLayer := makeControlLayers(normalized, cavityFace, separateSwitch, cavityDepth, switchCavityMM, flattened, neighborLayers, edgeMarginMM, routeWebMM, floorMM, potClearanceMM)

	holesLayer := makeHolesLayer(normalized, cavityFace, flattened)

	fretLayer, datumLayer, centerlineLayer, textLayer, datumOrigin := makeReferenceLayers(normalized, fretboard, datum, bodyBounds)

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

	totalBounds := planBounds(layers)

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
