package plans

// Spec is the complete parametric specification of an electric guitar build,
// with all lengths, coordinates, and depths in millimetres (mm).
type Spec struct {
	Name          string            `json:"name"`
	Style         string            `json:"style,omitempty"`      // optional preset: "s", "t", "single-cut", "sg", "superstrat", "offset"
	Handedness    string            `json:"handedness,omitempty"` // "right" (default) or "left"
	Strings       int               `json:"strings,omitempty"`    // default 6
	Body          BodySpec          `json:"body"`
	Neck          NeckSpec          `json:"neck"`
	Bridge        BridgeSpec        `json:"bridge"`
	Pickups       []PickupSpec      `json:"pickups,omitempty"`
	ControlCavity ControlCavitySpec `json:"controlCavity"`
	Knobs         []KnobSpec        `json:"knobs,omitempty"`
	Switch        *SwitchSpec       `json:"switch,omitempty"`
	Jack          *JackSpec         `json:"jack,omitempty"`
	KeepoutZones  []KeepoutZone     `json:"keepoutZones,omitempty"`
	Notes         string            `json:"notes,omitempty"`
}

// BodySpec defines the guitar body outline and thickness.
type BodySpec struct {
	Shape                  string  `json:"shape"` // "st", "te", "lp", "ex", "v", or "custom"
	Wood                   string  `json:"wood,omitempty"`
	ThicknessMM            float64 `json:"thicknessMM"`
	EdgeRadiusMM           float64 `json:"edgeRadiusMM,omitempty"`
	BackRoundoverMM        float64 `json:"backRoundoverMM,omitempty"`
	Outline                []Point `json:"outline"`
	OutlineMode            string  `json:"outlineMode,omitempty"` // "spline" (default) or "polygon"
	SplineSegmentsPerPoint int     `json:"splineSegmentsPerPoint,omitempty"`
}

// NeckSpec defines the scale, frets, fretboard taper, and neck pocket.
type NeckSpec struct {
	Wood              string         `json:"wood,omitempty"`
	FretboardWood     string         `json:"fretboardWood,omitempty"`
	Scale             ScaleSpec      `json:"scale"`
	FretCount         int            `json:"fretCount"`
	NutWidthMM        float64        `json:"nutWidthMM"`
	EndWidthMM        float64        `json:"endWidthMM"`
	FretboardRadiusMM float64        `json:"fretboardRadiusMM,omitempty"`
	BoardOverhangMM   float64        `json:"boardOverhangMM,omitempty"`
	FretSlotDepthMM   float64        `json:"fretSlotDepthMM,omitempty"`
	FretSlotWidthMM   float64        `json:"fretSlotWidthMM,omitempty"`
	FretTangWidthMM   float64        `json:"fretTangWidthMM,omitempty"`
	HeelShape         string         `json:"heelShape,omitempty"`      // "rounded" or "squared"
	BodyScaleMM       float64        `json:"bodyScaleMM,omitempty"`    // optional body/bridge scale for mismatch checks
	ConversionNeck    bool           `json:"conversionNeck,omitempty"` // explicit conversion neck exemption
	Pocket            NeckPocketSpec `json:"pocket"`
}

// NeckPocketSpec defines the body's neck pocket route and bolt holes.
type NeckPocketSpec struct {
	Center           Point   `json:"center"`
	LengthMM         float64 `json:"lengthMM"`
	WidthMM          float64 `json:"widthMM"`
	CornerRadiusMM   float64 `json:"cornerRadiusMM,omitempty"`
	DepthMM          float64 `json:"depthMM"`
	HeelShape        string  `json:"heelShape,omitempty"`        // "rounded" or "squared"
	AngleDeg         float64 `json:"angleDeg,omitempty"`         // pocket pitch angle (required for TOM / non-recessed Floyd)
	ShimOrBreakAngle bool    `json:"shimOrBreakAngle,omitempty"` // explicit shim or set-neck break angle declaration
	MountingHoles    []Point `json:"mountingHoles,omitempty"`
}

// BridgeSpec defines the bridge position, routing, string spacing, and mounting holes.
// Center is the saddle reference point on the centerline (used for scale length
// and fret placement). RouteCenter, if non-nil, overrides the center used for the
// bridge route/footprint rectangle.
// Supported tremolo types: "trem", "trem_2point", "vintage_trem", "tremolo".
// Fixed types (e.g. "hardtail", "fixed", "tune-o-matic", "multiscale-fixed")
// set StringThrough=true to generate back-side STRING_FERRULE counterbores.
type BridgeSpec struct {
	Type              string     `json:"type"`
	Center            Point      `json:"center"`
	RouteCenter       *Point     `json:"routeCenter,omitempty"`
	LengthMM          float64    `json:"lengthMM"` // X span along strings
	WidthMM           float64    `json:"widthMM"`  // Y span across strings
	CornerRadiusMM    float64    `json:"cornerRadiusMM,omitempty"`
	RouteDepthMM      float64    `json:"routeDepthMM"` // 0 for top-mount reference only; >0 for bridge pocket/through-cut
	StringSpacingMM   float64    `json:"stringSpacingMM"`
	StringThrough     bool       `json:"stringThrough,omitempty"`
	TremBlockLengthMM float64    `json:"tremBlockLengthMM,omitempty"`
	AngleDeg          float64    `json:"angleDeg,omitempty"`
	Holes             []HoleSpec `json:"holes,omitempty"`
}

// PickupSpec defines a single pickup cavity route.
type PickupSpec struct {
	Slot           string  `json:"slot"`                // "bridge", "middle", "neck", etc.
	Type           string  `json:"type"`                // "single", "humbucker", "p90", "p90_stack", "charlie_christian", etc.
	MountType      string  `json:"mountType,omitempty"` // "pickguard", "ring", or "direct"
	Center         Point   `json:"center"`
	LengthMM       float64 `json:"lengthMM"` // X span along strings
	WidthMM        float64 `json:"widthMM"`  // Y span across strings
	CornerRadiusMM float64 `json:"cornerRadiusMM,omitempty"`
	DepthMM        float64 `json:"depthMM"`
	HeightMM       float64 `json:"heightMM,omitempty"` // optional selected pickup body height
	AngleDeg       float64 `json:"angleDeg,omitempty"`
}

// ControlCavitySpec defines the electronics control cavity route.
// Access is "front" (routed from the top face, S-style) or "rear" (routed from
// the back face with a recessed CONTROL_PLATE, single-cut style). Side is
// accepted for backwards compatibility ("top" -> "front", "rear" -> "rear").
type ControlCavitySpec struct {
	Polygon          []Point `json:"polygon,omitempty"`
	Center           Point   `json:"center"`
	LengthMM         float64 `json:"lengthMM"`
	WidthMM          float64 `json:"widthMM"`
	CornerRadiusMM   float64 `json:"cornerRadiusMM,omitempty"`
	DepthMM          float64 `json:"depthMM"`
	Access           string  `json:"access,omitempty"`        // "front" or "rear"
	Side             string  `json:"side,omitempty"`          // legacy alias ("top" | "rear")
	PotType          string  `json:"potType,omitempty"`       // "short_shaft", "standard", "long_shaft"
	CoverMaterial    string  `json:"coverMaterial,omitempty"` // "plastic" or "wood"
	CoverThicknessMM float64 `json:"coverThicknessMM,omitempty"`
	RabbetDepthMM    float64 `json:"rabbetDepthMM,omitempty"`
	CarvedTop        bool    `json:"carvedTop,omitempty"`
}

// KnobSpec defines a potentiometer mounting hole and knob footprint.
type KnobSpec struct {
	Name           string  `json:"name"`
	Center         Point   `json:"center"`
	HoleDiameterMM float64 `json:"holeDiameterMM"`
	KnobDiameterMM float64 `json:"knobDiameterMM,omitempty"`
}

// SwitchSpec defines a selector switch route/hole.
type SwitchSpec struct {
	Type           string  `json:"type"` // "blade" or "toggle"
	Center         Point   `json:"center"`
	SlotLengthMM   float64 `json:"slotLengthMM,omitempty"`
	SlotWidthMM    float64 `json:"slotWidthMM,omitempty"`
	HoleDiameterMM float64 `json:"holeDiameterMM,omitempty"`
	AngleDeg       float64 `json:"angleDeg,omitempty"`
	DepthMM        float64 `json:"depthMM,omitempty"`
	SeparateCavity *bool   `json:"separateCavity,omitempty"`
}

// JackSpec defines the output jack bore or route.
// Type is "face" (top-mounted jack, must lie inside the outline with edge
// margin; "top" is accepted as an alias) or "edge" (side-mounted rim jack,
// rendered as an outline marker + bore axis and exempt from the inside rule).
type JackSpec struct {
	Type       string  `json:"type"` // "face" or "edge"
	Center     Point   `json:"center"`
	DiameterMM float64 `json:"diameterMM"`
	DepthMM    float64 `json:"depthMM,omitempty"`
}

// HoleSpec defines a drilled hole (bridge studs, string ferrules, strap pins, etc.).
type HoleSpec struct {
	Name       string  `json:"name"`
	Center     Point   `json:"center"`
	DiameterMM float64 `json:"diameterMM"`
	DepthMM    float64 `json:"depthMM,omitempty"` // ignored when Through is true
	Through    bool    `json:"through,omitempty"`
}
