package render

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	plans "github.com/winterstim/guitarhub-core/plans"
)

// FmtNum formats v with up to decimals decimal places, normalizing -0 to 0
// and trimming trailing fractional zeroes for deterministic text output.
func FmtNum(v float64, decimals int) string {
	pow := math.Pow10(decimals)
	rounded := math.Round(v*pow) / pow
	if math.Abs(rounded) < 1e-12 {
		rounded = 0
	}
	s := strconv.FormatFloat(rounded, 'f', decimals, 64)
	if decimals > 0 && strings.ContainsRune(s, '.') {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	if s == "-0" {
		return "0"
	}
	return s
}

// FmtMM formats a millimetre value deterministically to 3 decimal places.
func FmtMM(v float64) string {
	return FmtNum(v, 3)
}

// FmtPT formats a PDF point value deterministically to 4 decimal places.
func FmtPT(v float64) string {
	return FmtNum(v, 4)
}

// LayerStyle selects the DXF layer-naming convention emitted by WriteDXFWithOptions.
type LayerStyle string

const (
	// LayerStyleGeneric emits deterministic uppercase operation-and-depth DXF layer names.
	LayerStyleGeneric LayerStyle = "generic"
	// LayerStyleVCarve emits Vectric VCarve / Aspire toolpath-type DXF layer names.
	LayerStyleVCarve LayerStyle = "vcarve"
	// LayerStyleFusion emits Autodesk Fusion 360 sketch-group DXF layer names.
	LayerStyleFusion LayerStyle = "fusion"
)

func normalizeLayerStyle(style LayerStyle) (LayerStyle, error) {
	switch LayerStyle(strings.ToLower(strings.TrimSpace(string(style)))) {
	case "", LayerStyleGeneric:
		return LayerStyleGeneric, nil
	case LayerStyleVCarve:
		return LayerStyleVCarve, nil
	case LayerStyleFusion:
		return LayerStyleFusion, nil
	default:
		return "", fmt.Errorf("unsupported DXF layer style %q: want %q, %q, or %q",
			style, LayerStyleGeneric, LayerStyleVCarve, LayerStyleFusion)
	}
}

// DXFLayerName returns a deterministic uppercase DXF layer name encoding the
// operation layer and routing depth (e.g. OUTLINE_THROUGH, NECK_POCKET_D16MM).
func DXFLayerName(layerName string, depthMM float64, through bool) string {
	base := strings.ToUpper(strings.TrimSpace(layerName))
	if through {
		return base + "_THROUGH"
	}
	if depthMM <= 0 {
		if base == "BRIDGE" {
			return "BRIDGE_REF"
		}
		return base
	}
	depthStr := strings.ReplaceAll(FmtMM(depthMM), ".", "_")
	return fmt.Sprintf("%s_D%sMM", base, depthStr)
}

// DXFLayerNameForFace returns DXFLayerName prefixed with BACK_ when face is
// plans.FaceBack (unless the layer name already starts with BACK_).
func DXFLayerNameForFace(layerName, face string, depthMM float64, through bool) string {
	name := DXFLayerName(layerName, depthMM, through)
	if strings.EqualFold(strings.TrimSpace(face), "back") && !strings.HasPrefix(name, "BACK_") {
		return "BACK_" + name
	}
	return name
}

// DXFLayerNameWithStyle returns a deterministic, unambiguous DXF layer name
// encoding the operation layer, face, depth, and through-cut status in the
// requested LayerStyle (defaulting to LayerStyleGeneric).
func DXFLayerNameWithStyle(layerName, face string, depthMM float64, through bool, style LayerStyle) string {
	normStyle, err := normalizeLayerStyle(style)
	if err != nil {
		normStyle = LayerStyleGeneric
	}
	switch normStyle {
	case LayerStyleVCarve:
		return vcarveDXFLayerName(layerName, face, depthMM, through)
	case LayerStyleFusion:
		return fusionDXFLayerName(layerName, face, depthMM, through)
	default:
		return DXFLayerNameForFace(layerName, face, depthMM, through)
	}
}

type vcarveSpec struct {
	op      string
	noun    string
	refOnly bool
}

var vcarveLayers = map[string]vcarveSpec{
	plans.LayerOutline:          {op: "Profile", noun: "Outline"},
	plans.LayerNeckPocket:       {op: layerPocket, noun: "Neck"},
	plans.LayerPickupRoutes:     {op: layerPocket, noun: "Pickups"},
	plans.LayerControlCavity:    {op: layerPocket, noun: "Control"},
	plans.LayerControlPlate:     {op: "Rabbet", noun: "ControlPlate"},
	plans.LayerSwitchCavity:     {op: layerPocket, noun: "Switch"},
	plans.LayerBridge:           {op: layerPocket, noun: "Bridge"},
	plans.LayerTremBlockRoute:   {op: "Profile", noun: "TremBlock"},
	plans.LayerTremSpringCavity: {op: layerPocket, noun: "TremSpring"},
	plans.LayerBackPlate:        {op: "Rabbet", noun: "BackPlate"},
	plans.LayerStringFerrules:   {op: "Drill", noun: "Ferrules"},
	plans.LayerHoles:            {op: "Drill", noun: "Holes"},
	plans.LayerFretSlots:        {op: "Slot", noun: "Frets"},
	plans.LayerDatum:            {op: layerReference, noun: "Datum", refOnly: true},
	plans.LayerCenterline:       {op: layerReference, noun: "Centerline", refOnly: true},
	plans.LayerText:             {op: layerReference, noun: "Text", refOnly: true},
}

func vcarveDXFLayerName(layerName, face string, depthMM float64, through bool) string {
	base := strings.ToUpper(strings.TrimSpace(layerName))
	spec := vcarveSpec{op: layerPocket, noun: titleToken(base)}
	if known, ok := vcarveLayers[base]; ok {
		spec = known
	}

	var name string
	switch {
	case spec.refOnly || (!through && depthMM <= 0):
		name = "Ref_" + spec.noun
	case through:
		name = spec.op + "_" + spec.noun + "_Through"
	default:
		depthStr := strings.ReplaceAll(FmtMM(depthMM), ".", "_")
		name = fmt.Sprintf("%s_%s_%smm", spec.op, spec.noun, depthStr)
	}

	if strings.EqualFold(strings.TrimSpace(face), plans.FaceBack) && !strings.HasPrefix(name, "Back_") {
		return "Back_" + name
	}
	return name
}

func fusionDXFLayerName(layerName, face string, depthMM float64, through bool) string {
	base := strings.ToUpper(strings.TrimSpace(layerName))
	depthStr := strings.ReplaceAll(FmtMM(depthMM), ".", "_")
	withDepth := func(prefix string) string {
		if through {
			return prefix + "_Through"
		}
		if depthMM <= 0 {
			return prefix + "_Ref"
		}
		return fmt.Sprintf("%s_%smm", prefix, depthStr)
	}

	prefixes := map[string]string{
		plans.LayerNeckPocket: "Neck_Pocket", plans.LayerPickupRoutes: "Pickup_Cavities", plans.LayerControlCavity: "Control_Cavity", plans.LayerControlPlate: "Control_Plate", plans.LayerSwitchCavity: "Switch_Cavity", plans.LayerTremBlockRoute: "Trem_Block", plans.LayerTremSpringCavity: "Trem_Spring", plans.LayerBackPlate: "Back_Plate", plans.LayerStringFerrules: "Ferrules", plans.LayerFretSlots: "Fret_Slots",
	}
	fixed := map[string]string{plans.LayerDatum: "Datum", plans.LayerCenterline: "Centerline", plans.LayerText: "Annotations"}
	var name string
	switch {
	case base == plans.LayerOutline:
		name = fusionSpecialDepth(through, depthMM, "Body_Outline", "Body_Outline_Ref", "Body_Outline_"+depthStr+"mm")
	case base == plans.LayerBridge:
		name = fusionSpecialDepth(through, depthMM, "Bridge_Through", "Bridge_Ref", "Bridge_Pocket_"+depthStr+"mm")
	case base == plans.LayerHoles:
		name = fusionSpecialDepth(through, depthMM, "Drill_Holes_Through", "Holes_Ref", "Drill_Holes_"+depthStr+"mm")
	case fixed[base] != "":
		name = fixed[base]
	case prefixes[base] != "":
		name = withDepth(prefixes[base])
	default:
		name = withDepth(titleToken(base))
	}

	if strings.EqualFold(strings.TrimSpace(face), plans.FaceBack) && !strings.HasPrefix(name, "Back_") {
		return "Back_" + name
	}
	return name
}

func fusionSpecialDepth(through bool, depth float64, throughName, refName, depthName string) string {
	if through {
		return throughName
	}
	if depth <= 0 {
		return refName
	}
	return depthName
}

func titleToken(s string) string {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(s)), "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	joined := strings.Join(parts, "")
	if joined == "" {
		return "Custom"
	}
	return joined
}

// effectiveFace resolves an entity's face, falling back to its layer face.
func effectiveFace(entityFace, layerFace string) string {
	if f := strings.TrimSpace(entityFace); f != "" {
		return f
	}
	return strings.TrimSpace(layerFace)
}

func isTopVisible(entityFace, layerFace string, through bool) bool {
	return through || !strings.EqualFold(effectiveFace(entityFace, layerFace), plans.FaceBack)
}

func isBackVisible(entityFace, layerFace string, through bool) bool {
	return through || strings.EqualFold(effectiveFace(entityFace, layerFace), plans.FaceBack)
}

type groupedWarning struct {
	warning plans.Warning
	count   int
}

func deduplicateWarnings(warnings []plans.Warning) []groupedWarning {
	type warnKey struct {
		code string
		msg  string
	}
	indexByKey := make(map[warnKey]int, len(warnings))
	out := make([]groupedWarning, 0, len(warnings))
	for _, w := range warnings {
		key := warnKey{
			code: w.Code,
			msg:  strings.TrimSpace(w.Msg),
		}
		if idx, exists := indexByKey[key]; exists {
			out[idx].count++
			continue
		}
		indexByKey[key] = len(out)
		w.Msg = key.msg
		out = append(out, groupedWarning{
			warning: w,
			count:   1,
		})
	}
	return out
}
