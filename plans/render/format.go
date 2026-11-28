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

func vcarveDXFLayerName(layerName, face string, depthMM float64, through bool) string {
	type vcarveSpec struct {
		op      string
		noun    string
		refOnly bool
	}
	base := strings.ToUpper(strings.TrimSpace(layerName))
	spec := vcarveSpec{op: "Pocket", noun: titleToken(base)}
	switch base {
	case plans.LayerOutline:
		spec = vcarveSpec{op: "Profile", noun: "Outline"}
	case plans.LayerNeckPocket:
		spec = vcarveSpec{op: "Pocket", noun: "Neck"}
	case plans.LayerPickupRoutes:
		spec = vcarveSpec{op: "Pocket", noun: "Pickups"}
	case plans.LayerControlCavity:
		spec = vcarveSpec{op: "Pocket", noun: "Control"}
	case plans.LayerControlPlate:
		spec = vcarveSpec{op: "Rabbet", noun: "ControlPlate"}
	case plans.LayerSwitchCavity:
		spec = vcarveSpec{op: "Pocket", noun: "Switch"}
	case plans.LayerBridge:
		spec = vcarveSpec{op: "Pocket", noun: "Bridge"}
	case plans.LayerTremBlockRoute:
		spec = vcarveSpec{op: "Profile", noun: "TremBlock"}
	case plans.LayerTremSpringCavity:
		spec = vcarveSpec{op: "Pocket", noun: "TremSpring"}
	case plans.LayerBackPlate:
		spec = vcarveSpec{op: "Rabbet", noun: "BackPlate"}
	case plans.LayerStringFerrules:
		spec = vcarveSpec{op: "Drill", noun: "Ferrules"}
	case plans.LayerHoles:
		spec = vcarveSpec{op: "Drill", noun: "Holes"}
	case plans.LayerFretSlots:
		spec = vcarveSpec{op: "Slot", noun: "Frets"}
	case plans.LayerDatum:
		spec = vcarveSpec{op: "Ref", noun: "Datum", refOnly: true}
	case plans.LayerCenterline:
		spec = vcarveSpec{op: "Ref", noun: "Centerline", refOnly: true}
	case plans.LayerText:
		spec = vcarveSpec{op: "Ref", noun: "Text", refOnly: true}
	}

	var name string
	if spec.refOnly || (!through && depthMM <= 0) {
		name = "Ref_" + spec.noun
	} else if through {
		name = spec.op + "_" + spec.noun + "_Through"
	} else {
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

	var name string
	switch base {
	case plans.LayerOutline:
		if through {
			name = "Body_Outline"
		} else if depthMM <= 0 {
			name = "Body_Outline_Ref"
		} else {
			name = fmt.Sprintf("Body_Outline_%smm", depthStr)
		}
	case plans.LayerNeckPocket:
		name = withDepth("Neck_Pocket")
	case plans.LayerPickupRoutes:
		name = withDepth("Pickup_Cavities")
	case plans.LayerControlCavity:
		name = withDepth("Control_Cavity")
	case plans.LayerControlPlate:
		name = withDepth("Control_Plate")
	case plans.LayerSwitchCavity:
		name = withDepth("Switch_Cavity")
	case plans.LayerBridge:
		if through {
			name = "Bridge_Through"
		} else if depthMM <= 0 {
			name = "Bridge_Ref"
		} else {
			name = fmt.Sprintf("Bridge_Pocket_%smm", depthStr)
		}
	case plans.LayerTremBlockRoute:
		name = withDepth("Trem_Block")
	case plans.LayerTremSpringCavity:
		name = withDepth("Trem_Spring")
	case plans.LayerBackPlate:
		name = withDepth("Back_Plate")
	case plans.LayerStringFerrules:
		name = withDepth("Ferrules")
	case plans.LayerHoles:
		if through {
			name = "Drill_Holes_Through"
		} else if depthMM <= 0 {
			name = "Holes_Ref"
		} else {
			name = fmt.Sprintf("Drill_Holes_%smm", depthStr)
		}
	case plans.LayerFretSlots:
		name = withDepth("Fret_Slots")
	case plans.LayerDatum:
		name = "Datum"
	case plans.LayerCenterline:
		name = "Centerline"
	case plans.LayerText:
		name = "Annotations"
	default:
		name = withDepth(titleToken(base))
	}

	if strings.EqualFold(strings.TrimSpace(face), plans.FaceBack) && !strings.HasPrefix(name, "Back_") {
		return "Back_" + name
	}
	return name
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
