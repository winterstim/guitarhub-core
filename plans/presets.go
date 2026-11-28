package plans

import "strings"

// StylePreset defines default production dimensions and hardware geometry for a
// standard electric guitar style, taken from published maker and parts-maker
// specifications named next to each value. Any non-zero field on an input
// Spec overrides the preset value.
type StylePreset struct {
	Style                  string
	BodyThicknessMM        float64
	BackRoundoverMM        float64
	ScaleMM                float64
	FretCount              int
	NutWidthMM             float64
	EndWidthMM             float64
	FretboardRadiusMM      float64
	PickupLengthMM         float64
	PickupWidthMM          float64
	PickupDepthMM          float64
	PickupCornerRadiusMM   float64
	BridgeType             string
	BridgeLengthMM         float64
	BridgeWidthMM          float64
	BridgeStringSpacingMM  float64
	BridgeStringThrough    bool
	TremBlockLengthMM      float64
	TremSpringLengthMM     float64
	TremSpringWidthMM      float64
	TremSpringDepthMM      float64
	TremBlockPocketDepthMM float64
	NeckPocketLengthMM     float64
	NeckPocketWidthMM      float64
	NeckPocketDepthMM      float64
	NeckPocketHeelShape    string
	NeckPocketAngleDeg     float64
	ControlAccess          string
	ControlDepthMM         float64
	CoverThicknessMM       float64
	RabbetDepthMM          float64
	JackType               string
}

var stylePresets = map[string]StylePreset{
	"s": {
		Style:                 "s",
		BodyThicknessMM:       44.45, // 44.0–44.45 mm (1.73"–1.75")
		ScaleMM:               647.7, // 647.7–648 mm (25.5")
		FretCount:             22,    // 22-fret overhang
		NutWidthMM:            42.0,  // 42 mm (1.650") Player Series standard
		EndWidthMM:            56.0,  // matches 56 mm pocket width
		FretboardRadiusMM:     241.0, // 241 mm (9.5")
		PickupLengthMM:        18.0,  // Single-coil footprint
		PickupWidthMM:         70.0,
		PickupDepthMM:         19.05, // Warmoth modern top-rout 19.05 mm (3/4")
		PickupCornerRadiusMM:  4.0,   // >= 3.18 mm (1/4" bit radius)
		BridgeType:            bridgeVintageTrem,
		BridgeLengthMM:        42.0,
		BridgeWidthMM:         86.0,
		BridgeStringSpacingMM: 52.5,  // Gotoh 101/102 string spacing 52.5 mm
		TremBlockLengthMM:     37.0,  // stock tremolo block reference
		TremSpringLengthMM:    110.0, // rear spring cavity extending neck-ward from block
		TremSpringWidthMM:     58.0,
		TremSpringDepthMM:     16.0,        // 16 mm main spring cavity leaves >= 5 mm floor below top pickups
		NeckPocketLengthMM:    76.0,        // 76 mm (3")
		NeckPocketWidthMM:     56.0,        // 56 mm (2-3/16")
		NeckPocketDepthMM:     16.0,        // 16 mm (5/8")
		NeckPocketHeelShape:   heelRounded, // rounded S-style heel pocket
		NeckPocketAngleDeg:    0,           // flat bolt-on pocket
		ControlAccess:         accessFront, // top-routed under pickguard
		ControlDepthMM:        35.0,
		CoverThicknessMM:      2.5,      // Back spring cover plate
		RabbetDepthMM:         2.5,      // flush cover recess
		JackType:              jackFace, // front-mounted recessed jack boat
	},
	"t": {
		Style:                 "t",
		BodyThicknessMM:       44.45, // 44.45 mm (1.75") standard (42–45 mm practical)
		ScaleMM:               648.0, // 648 mm (25.5")
		FretCount:             22,    // 21 or 22 frets
		NutWidthMM:            42.0,  // 42 mm (1.650")
		EndWidthMM:            56.0,  // 56 mm pocket
		FretboardRadiusMM:     241.0, // 241 mm (9.5")
		PickupLengthMM:        18.0,
		PickupWidthMM:         70.0,
		PickupDepthMM:         19.05, // 19.05 mm (3/4") universal rout
		PickupCornerRadiusMM:  4.0,   // >= 3.18 mm
		BridgeType:            "hardtail",
		BridgeLengthMM:        39.0,
		BridgeWidthMM:         73.0,
		BridgeStringSpacingMM: 54.0,        // 10.8 mm/string x 5 spans
		BridgeStringThrough:   true,        // string-through ferrules
		NeckPocketLengthMM:    76.0,        // 76 mm (3")
		NeckPocketWidthMM:     56.0,        // 56 mm (2-3/16")
		NeckPocketDepthMM:     16.0,        // 16 mm (5/8")
		NeckPocketHeelShape:   heelSquared, // squared Tele heel pocket
		NeckPocketAngleDeg:    0,
		ControlAccess:         accessFront, // top control plate route
		ControlDepthMM:        35.0,
		JackType:              jackEdge, // Rim-mounted cup/plate jack
	},
	styleSingleCut: {
		Style:                 styleSingleCut,
		BodyThicknessMM:       50.0,  // carved-top single-cut thickness
		BackRoundoverMM:       4.76,  // 4.76 mm (3/16") back edge roundover
		ScaleMM:               628.6, // 628.6 mm (24.75")
		FretCount:             22,
		NutWidthMM:            43.05, // 43.05 mm (1.695")
		EndWidthMM:            56.5,
		FretboardRadiusMM:     304.8, // 304.8 mm (12")
		PickupLengthMM:        41.0,  // standard humbucker route
		PickupWidthMM:         81.0,
		PickupDepthMM:         22.4,             // JJ's humbucker 22.4 mm depth
		PickupCornerRadiusMM:  4.0,              // >= 3.18 mm
		BridgeType:            bridgeTuneOMatic, // TOM 73.82–73.99 mm span, 11 mm bores, 6.35 mm setback
		BridgeLengthMM:        51.0,
		BridgeWidthMM:         86.0,
		BridgeStringSpacingMM: 52.0,
		NeckPocketLengthMM:    76.0,
		NeckPocketWidthMM:     56.0,
		NeckPocketDepthMM:     16.0,
		NeckPocketHeelShape:   heelRounded,
		NeckPocketAngleDeg:    3.5,        // angled neck pocket/tenon required for TOM
		ControlAccess:         accessRear, // rear-routed control & upper-bout switch cavities
		ControlDepthMM:        44.0,       // Leaves ~6.0 mm ceiling (inside the usual 4.76–6.35 mm range)
		CoverThicknessMM:      2.5,        // Plastic cover plate
		RabbetDepthMM:         3.29,       // cover thickness + 0.79 mm (1/32") finish allowance
		JackType:              jackEdge,
	},
	"sg": {
		Style:                 "sg",
		BodyThicknessMM:       35.0, // 35–37 mm thin slab body
		BackRoundoverMM:       3.18,
		ScaleMM:               628.6, // 628.6 mm (24.75")
		FretCount:             22,
		NutWidthMM:            43.05, // 43.05 mm (1.695")
		EndWidthMM:            56.5,
		FretboardRadiusMM:     304.8, // 304.8 mm (12")
		PickupLengthMM:        41.0,
		PickupWidthMM:         81.0,
		PickupDepthMM:         19.05, // Warmoth 19.05 mm (3/4")
		PickupCornerRadiusMM:  4.0,
		BridgeType:            bridgeTuneOMatic, // TOM + stopbar
		BridgeLengthMM:        51.0,
		BridgeWidthMM:         86.0,
		BridgeStringSpacingMM: 52.0,
		NeckPocketLengthMM:    76.0,
		NeckPocketWidthMM:     56.0,
		NeckPocketDepthMM:     16.0,
		NeckPocketHeelShape:   heelRounded,
		NeckPocketAngleDeg:    2.5,        // TOM neck break angle
		ControlAccess:         accessRear, // rear control cavity
		ControlDepthMM:        30.0,       // leaves 5.0 mm ceiling (4–5 mm SG medium-shaft band)
		CoverThicknessMM:      2.5,
		RabbetDepthMM:         3.29, // cover + 0.79 mm
		JackType:              jackFace,
	},
	styleSuperstrat: {
		Style:                  styleSuperstrat,
		BodyThicknessMM:        44.0,  // >= 40 mm required for 37 mm Floyd Rose block
		ScaleMM:                648.0, // 648 mm (25.5")
		FretCount:              24,    // 24-fret modern neck
		NutWidthMM:             42.86, // 42.86–43 mm
		EndWidthMM:             58.0,  // 58 mm at 24th fret (Ibanez)
		FretboardRadiusMM:      304.8, // 304.8 mm (12") Floyd Rose / modern
		PickupLengthMM:         41.0,
		PickupWidthMM:          81.0,
		PickupDepthMM:          19.05, // 19.05 mm (3/4") direct-mount default
		PickupCornerRadiusMM:   4.0,
		BridgeType:             bridgeFloydRoseRecessed, // recessed Floyd Rose (73.99 mm studs, 10 mm bores)
		BridgeLengthMM:         42.0,
		BridgeWidthMM:          86.0,
		BridgeStringSpacingMM:  54.0,  // 10.8 mm/string
		TremBlockLengthMM:      37.0,  // 37 mm stock Floyd Rose brass block
		TremSpringLengthMM:     110.0, // rear spring cavity extending neck-ward from block
		TremSpringWidthMM:      58.0,
		TremSpringDepthMM:      16.0, // Electric Herald B1 16.13 mm / GuitarTemplates 16 mm main cavity
		TremBlockPocketDepthMM: 28.0, // Electric Herald B2 28.19 mm / GuitarTemplates 28 mm block pocket
		NeckPocketLengthMM:     76.0,
		NeckPocketWidthMM:      56.0, // Widens to 67 mm for 7-string in ApplyStylePreset
		NeckPocketDepthMM:      16.0,
		NeckPocketHeelShape:    heelRounded,
		NeckPocketAngleDeg:     0,
		ControlAccess:          accessRear, // rear-routed modern superstrat
		ControlDepthMM:         38.0,       // Leaves 6.0 mm ceiling
		CoverThicknessMM:       2.5,
		RabbetDepthMM:          3.29,
		JackType:               jackEdge,
	},
	styleOffset: {
		Style:                 styleOffset,
		BodyThicknessMM:       44.45, // 44.45 mm (1.75")
		ScaleMM:               648.0, // 648 mm (25.5") Jazzmaster (24" = 609.6 mm Jag/Mustang)
		FretCount:             22,
		NutWidthMM:            42.0, // 42 mm (1.650") Player Series offset
		EndWidthMM:            56.0,
		FretboardRadiusMM:     241.0, // 241 mm (9.5")
		PickupLengthMM:        36.0,
		PickupWidthMM:         86.0,
		PickupDepthMM:         19.05, // 19.05 mm (3/4")
		PickupCornerRadiusMM:  4.0,
		BridgeType:            "offset_jm", // 73.03 mm post span, 8.20 mm MIJ thimble bore
		BridgeLengthMM:        28.0,
		BridgeWidthMM:         82.0,
		BridgeStringSpacingMM: 52.5,
		NeckPocketLengthMM:    76.0,
		NeckPocketWidthMM:     56.0,
		NeckPocketDepthMM:     16.0,
		NeckPocketHeelShape:   heelRounded, // rounded offset heel
		NeckPocketAngleDeg:    0,
		ControlAccess:         accessFront, // pickguard-mounted controls
		ControlDepthMM:        35.0,
		JackType:              jackFace,
	},
}

func normalizeStyleKey(style string) string {
	switch strings.ToLower(strings.TrimSpace(style)) {
	case "s", "st", "str" + "at", "s-style":
		return "s"
	case "t", "te", "tele", "t-style":
		return "t"
	case styleSingleCut, "singlecut", "lp":
		return styleSingleCut
	case "sg", "double-cut":
		return "sg"
	case styleSuperstrat, "modern":
		return styleSuperstrat
	case styleOffset, "jm", "jag", "mustang":
		return styleOffset
	default:
		return ""
	}
}

// PresetForStyle returns the shop defaults for style (supporting
// aliases such as "st", "te", "lp", "sg", styleSuperstrat, styleOffset).
func PresetForStyle(style string) (StylePreset, bool) {
	key := normalizeStyleKey(style)
	if key == "" {
		return StylePreset{}, false
	}
	p, ok := stylePresets[key]
	return p, ok
}

// IsFactorySilhouette reports whether spec names a known brand silhouette
// preset ("st", "te", "lp", "ex", "v", "s", "t", styleSingleCut, "sg", styleOffset),
// triggering the neutral trademark & reference advisory.
func IsFactorySilhouette(s Spec) bool {
	if normalizeStyleKey(s.Style) != "" {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(s.Body.Shape)) {
	case "st", "te", "lp", "ex", "v", "s", "t", styleSingleCut, "sg", styleOffset:
		return true
	default:
		return false
	}
}

// ApplyStylePreset fills zero/empty fields on spec from the matching style
// preset (resolved from spec.Style first, then spec.Body.Shape). Explicitly
// supplied values on spec always override the preset.
func ApplyStylePreset(s Spec) Spec {
	key := normalizeStyleKey(s.Style)
	if key == "" {
		key = normalizeStyleKey(s.Body.Shape)
	}
	p, ok := stylePresets[key]
	if !ok {
		return s
	}
	applyPresetBody(&s, p)
	applyPresetNeck(&s, p, key)
	applyPresetBridge(&s, p)
	applyPresetPickups(&s, p)
	applyPresetControls(&s, p)
	return s
}

func applyPresetBody(s *Spec, p StylePreset) {
	if s.Style == "" {
		s.Style = p.Style
	}
	if s.Body.ThicknessMM == 0 {
		s.Body.ThicknessMM = p.BodyThicknessMM
	}
	if s.Body.BackRoundoverMM == 0 && p.BackRoundoverMM > 0 {
		s.Body.BackRoundoverMM = p.BackRoundoverMM
	}
}

func applyPresetNeck(s *Spec, p StylePreset, key string) {
	if s.Neck.Scale.LengthMM == 0 && s.Neck.Scale.BassMM == 0 && s.Neck.Scale.TrebleMM == 0 {
		s.Neck.Scale.LengthMM = p.ScaleMM
	}
	if s.Neck.FretCount == 0 {
		s.Neck.FretCount = p.FretCount
	}
	if s.Neck.NutWidthMM == 0 {
		s.Neck.NutWidthMM = p.NutWidthMM
	}
	if s.Neck.EndWidthMM == 0 {
		s.Neck.EndWidthMM = p.EndWidthMM
	}
	if s.Neck.FretboardRadiusMM == 0 {
		s.Neck.FretboardRadiusMM = p.FretboardRadiusMM
	}
	applyPresetPocket(s, p, key)
}

func applyPresetBridge(s *Spec, p StylePreset) {
	if s.Bridge.Type == "" {
		s.Bridge.Type = p.BridgeType
	}
	if s.Bridge.LengthMM == 0 {
		s.Bridge.LengthMM = p.BridgeLengthMM
	}
	if s.Bridge.WidthMM == 0 {
		s.Bridge.WidthMM = p.BridgeWidthMM
	}
	if s.Bridge.StringSpacingMM == 0 {
		s.Bridge.StringSpacingMM = p.BridgeStringSpacingMM
	}
	if !s.Bridge.StringThrough && p.BridgeStringThrough {
		s.Bridge.StringThrough = true
	}
	if s.Bridge.TremBlockLengthMM == 0 && p.TremBlockLengthMM > 0 {
		s.Bridge.TremBlockLengthMM = p.TremBlockLengthMM
	}
}

func applyPresetPickups(s *Spec, p StylePreset) {
	for i := range s.Pickups {
		if s.Pickups[i].LengthMM == 0 {
			s.Pickups[i].LengthMM = p.PickupLengthMM
		}
		if s.Pickups[i].WidthMM == 0 {
			s.Pickups[i].WidthMM = p.PickupWidthMM
		}
		if s.Pickups[i].DepthMM == 0 {
			s.Pickups[i].DepthMM = p.PickupDepthMM
		}
		if s.Pickups[i].CornerRadiusMM == 0 {
			s.Pickups[i].CornerRadiusMM = p.PickupCornerRadiusMM
		}
		if s.Pickups[i].MountType == "" && p.ControlAccess == accessFront {
			s.Pickups[i].MountType = mountPickguard
		}
	}
}

func applyPresetControls(s *Spec, p StylePreset) {
	if s.ControlCavity.Access == "" && s.ControlCavity.Side == "" {
		s.ControlCavity.Access = p.ControlAccess
	}
	if s.ControlCavity.DepthMM == 0 {
		s.ControlCavity.DepthMM = p.ControlDepthMM
	}
	if s.ControlCavity.CoverThicknessMM == 0 && p.CoverThicknessMM > 0 {
		s.ControlCavity.CoverThicknessMM = p.CoverThicknessMM
	}
	if s.ControlCavity.RabbetDepthMM == 0 && p.RabbetDepthMM > 0 {
		s.ControlCavity.RabbetDepthMM = p.RabbetDepthMM
	}
	if s.Jack != nil && s.Jack.Type == "" && p.JackType != "" {
		s.Jack.Type = p.JackType
	}
}

func applyPresetPocket(s *Spec, p StylePreset, key string) {
	if s.Neck.Pocket.LengthMM == 0 {
		s.Neck.Pocket.LengthMM = p.NeckPocketLengthMM
	}
	if s.Neck.Pocket.WidthMM == 0 {
		if key == styleSuperstrat && s.Strings >= 7 {
			s.Neck.Pocket.WidthMM = 67.0 // 7-string heel 67 mm (2-5/8")
		} else {
			s.Neck.Pocket.WidthMM = p.NeckPocketWidthMM
		}
	}
	if s.Neck.Pocket.DepthMM == 0 {
		s.Neck.Pocket.DepthMM = p.NeckPocketDepthMM
	}
	if s.Neck.Pocket.HeelShape == "" {
		s.Neck.Pocket.HeelShape = p.NeckPocketHeelShape
	}
	if s.Neck.Pocket.AngleDeg == 0 && p.NeckPocketAngleDeg > 0 {
		s.Neck.Pocket.AngleDeg = p.NeckPocketAngleDeg
	}
}
