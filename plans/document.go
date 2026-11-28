package plans

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
	"unicode/utf8"
)

// GuitarHub document schema constants (matching guitarhub-api strict.go).
const (
	docBodyMinX, docBodyMaxX = -60.01, -0.99
	docBodyMinZ, docBodyMaxZ = -26.01, 26.01
	docHeadMinX, docHeadMaxX = 30.49, 56.01
	docHeadMinZ, docHeadMaxZ = -10.01, 10.01

	docMaxOutlinePoints = 256
	docMaxSeats         = 12
	docMaxStops         = 16
	docMaxPlacements    = 48
	docMaxPrints        = 8
	docMaxName          = 255
	docMaxNotes         = 2000
)

type docPoint [2]float64

type ghDoc struct {
	Version    int      `json:"version"`
	Handedness string   `json:"handedness"`
	Body       *ghBody  `json:"body"`
	Neck       *ghNeck  `json:"neck"`
	Hardware   *ghHard  `json:"hardware"`
	Notes      *ghNotes `json:"notes"`
}

type ghBody struct {
	Shape        string     `json:"shape"`
	Outline      *ghOutline `json:"outline"`
	Print        *ghPrint   `json:"print"`
	Prints       []ghPrint  `json:"prints"`
	Wood         string     `json:"wood"`
	Binding      *bool      `json:"binding"`
	BindingColor string     `json:"bindingColor"`
	Finish       *ghFinish  `json:"finish"`
	Pickguard    *ghGuard   `json:"pickguard"`
}

type ghOutline struct {
	Points    []docPoint `json:"points"`
	Thickness float64    `json:"thickness"`
	Top       float64    `json:"top"`
	Edge      float64    `json:"edge"`
}

type ghPrint struct {
	Mode      string  `json:"mode"`
	Color     string  `json:"color"`
	X         float64 `json:"x"`
	Z         float64 `json:"z"`
	Width     float64 `json:"width"`
	Rotation  float64 `json:"rotation"`
	Opacity   float64 `json:"opacity"`
	ImageName string  `json:"imageName"`
	Fill      *bool   `json:"fill"`
	Back      *bool   `json:"back"`
	ID        string  `json:"id"`
	Hidden    *bool   `json:"hidden"`
	Feather   float64 `json:"feather"`
	Locked    *bool   `json:"locked"`
}

type ghFinish struct {
	Natural  *bool    `json:"natural"`
	Material string   `json:"material"`
	Paint    *ghPaint `json:"paint"`
}

type ghPaint struct {
	Mode     string   `json:"mode"`
	Plane    string   `json:"plane"`
	AngleDeg float64  `json:"angleDeg"`
	Power    float64  `json:"power"`
	Smooth   float64  `json:"smooth"`
	Stops    []ghStop `json:"stops"`
}

type ghStop struct {
	Pos   float64 `json:"pos"`
	Color string  `json:"color"`
}

type ghGuard struct {
	On      *bool      `json:"on"`
	Color   string     `json:"color"`
	Outline []docPoint `json:"outline"`
}

type ghNeck struct {
	Headstock        string       `json:"headstock"`
	Wood             string       `json:"wood"`
	Finish           string       `json:"finish"`
	Appearance       *ghFinish    `json:"appearance"`
	Binding          *bool        `json:"binding"`
	BindingColor     string       `json:"bindingColor"`
	HeadBinding      *bool        `json:"headBinding"`
	HeadBindingColor string       `json:"headBindingColor"`
	HeadPlate        *ghPlate     `json:"headPlate"`
	HeadstockOutline *ghHeadstock `json:"headstockOutline"`
	Scale            float64      `json:"scale"`
	Profile          *ghProfile   `json:"profile"`
	NutWidth         float64      `json:"nutWidth"`
	EndWidth         float64      `json:"endWidth"`
	Fretboard        *ghFretboard `json:"fretboard"`
}

type ghPlate struct {
	On      *bool      `json:"on"`
	Color   string     `json:"color"`
	Outline []docPoint `json:"outline"`
	Print   *ghPrint   `json:"print"`
}

type ghHeadstock struct {
	Points    []docPoint `json:"points"`
	Top       float64    `json:"top"`
	Thickness float64    `json:"thickness"`
	Seats     []docPoint `json:"seats"`
	Sides     []string   `json:"sides"`
}

type ghProfile struct {
	Depth1  float64 `json:"depth1"`
	Depth12 float64 `json:"depth12"`
	Shape   float64 `json:"shape"`
}

type ghFretboard struct {
	Wood   string   `json:"wood"`
	Finish string   `json:"finish"`
	Frets  float64  `json:"frets"`
	Radius float64  `json:"radius"`
	Inlay  *ghInlay `json:"inlay"`
}

type ghInlay struct {
	Preset          string        `json:"preset"`
	Layout          string        `json:"layout"`
	Color           string        `json:"color"`
	Material        string        `json:"material"`
	CustomImageName string        `json:"customImageName"`
	CustomMode      string        `json:"customMode"`
	Spanning        *ghSpanning   `json:"spanning"`
	Placements      []ghPlacement `json:"placements"`
	Mirror          *bool         `json:"mirror"`
}

type ghSpanning struct {
	FretStart float64 `json:"fretStart"`
	FretEnd   float64 `json:"fretEnd"`
	Scale     float64 `json:"scale"`
	OffsetX   float64 `json:"offsetX"`
	OffsetY   float64 `json:"offsetY"`
	Rotation  float64 `json:"rotation"`
	ColorMode string  `json:"colorMode"`
}

type ghPlacement struct {
	Fret     float64 `json:"fret"`
	OffsetX  float64 `json:"offsetX"`
	OffsetY  float64 `json:"offsetY"`
	Scale    float64 `json:"scale"`
	Rotation float64 `json:"rotation"`
}

type ghHard struct {
	Bridge        string    `json:"bridge"`
	Pickups       []string  `json:"pickups"`
	Tuner         string    `json:"tuner"`
	ActivePickups *bool     `json:"activePickups"`
	SecondTone    *bool     `json:"secondTone"`
	Colors        *ghColors `json:"colors"`
}

type ghColors struct {
	Metal       string `json:"metal"`
	Plastic     string `json:"plastic"`
	PickupMetal string `json:"pickupMetal"`
}

type ghNotes struct {
	Request        string `json:"request"`
	Reference1Name string `json:"reference1Name"`
	Reference2Name string `json:"reference2Name"`
}

// FromDocumentJSON parses and validates a GuitarHub version-1 document JSON
// (whose coordinates and measurements are in cm) and converts it into a
// production Spec (in mm) ready for plans.Generate.
func FromDocumentJSON(raw []byte) (Spec, error) {
	if err := checkDocKeys(raw); err != nil {
		return Spec{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var d ghDoc
	if err := dec.Decode(&d); err != nil {
		return Spec{}, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("document JSON failed decode (%v) against schema version 1 limit; provide valid schema fields.", err),
			Err:  ErrInvalidSpec,
		}
	}
	if dec.More() {
		return Spec{}, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  "document JSON contains trailing bytes beyond the 1-object JSON limit; remove trailing data.",
			Err:  ErrInvalidSpec,
		}
	}
	if err := validateGHDoc(&d); err != nil {
		return Spec{}, err
	}

	const cmToMM = 10.0

	shape := "st"
	wood := "alder"
	if d.Body != nil {
		if d.Body.Shape != "" {
			shape = d.Body.Shape
		}
		if d.Body.Wood != "" {
			wood = d.Body.Wood
		}
	}

	bodySpec, ok := defaultBodyOutline(shape)
	if !ok {
		return Spec{}, &ValidationError{
			Code:      CodeInvalidSpec,
			BodyShape: shape,
			Msg:       fmt.Sprintf("body.shape %q is outside the st/te/lp/ex/v preset limit; choose a supported GuitarHub shape.", shape),
			Err:       ErrInvalidSpec,
		}
	}
	bodySpec.Wood = wood

	if d.Body != nil && d.Body.Outline != nil {
		pts := make([]Point, len(d.Body.Outline.Points))
		for i, p := range d.Body.Outline.Points {
			pts[i] = Point{X: p[0] * cmToMM, Y: p[1] * cmToMM}
		}
		bodySpec.Outline = pts
		if d.Body.Outline.Thickness > 0 {
			bodySpec.ThicknessMM = d.Body.Outline.Thickness * cmToMM
		}
		if d.Body.Outline.Edge > 0 {
			bodySpec.EdgeRadiusMM = d.Body.Outline.Edge * cmToMM
		}
	}

	handedness := "right"
	if d.Handedness != "" {
		handedness = d.Handedness
	}

	// Neck defaults matching GuitarHub neck.ts (25.5"/64.9cm, 22 frets).
	scaleMM := 649.0
	nutWidthMM := 44.1
	endWidthMM := 56.7
	fretCount := 22
	radiusMM := 241.0
	neckWood := "maple"
	boardWood := "rosewood"
	if d.Neck != nil {
		if d.Neck.Wood != "" {
			neckWood = d.Neck.Wood
		}
		if d.Neck.Scale > 0 {
			scaleMM = d.Neck.Scale * cmToMM
		}
		if d.Neck.NutWidth > 0 {
			nutWidthMM = d.Neck.NutWidth * cmToMM
		}
		if d.Neck.EndWidth > 0 {
			endWidthMM = d.Neck.EndWidth * cmToMM
		}
		if d.Neck.Fretboard != nil {
			if d.Neck.Fretboard.Wood != "" {
				boardWood = d.Neck.Fretboard.Wood
			}
			if d.Neck.Fretboard.Frets > 0 {
				fretCount = int(d.Neck.Fretboard.Frets)
			}
			if d.Neck.Fretboard.Radius > 0 {
				radiusMM = d.Neck.Fretboard.Radius * cmToMM
			}
		}
	}

	// GuitarHub neck.ts nutXFor: anchors board end where a 22-fret board ends.
	const defaultNutXMM = 305.0
	endAt := func(frets int) float64 {
		return (defaultNutXMM - FretPosition(scaleMM, frets)) - DefaultBoardOverhangMM
	}
	nutXMM := defaultNutXMM + (endAt(22) - endAt(fretCount))
	bridgeSaddleXMM := nutXMM - scaleMM

	// Neck pocket dimensions placed safely inside each body's neck throat (>= 6 mm edge margin).
	pocket := NeckPocketSpec{
		Center:         Point{X: -130.0, Y: -2.0},
		LengthMM:       66.0,
		WidthMM:        36.0,
		CornerRadiusMM: 6.0,
		DepthMM:        16.0,
		MountingHoles: []Point{
			{X: -150.0, Y: -11.0},
			{X: -150.0, Y: 7.0},
			{X: -110.0, Y: -11.0},
			{X: -110.0, Y: 7.0},
		},
	}
	if shape == "ex" || shape == "v" {
		pocket = NeckPocketSpec{
			Center:         Point{X: -150.0, Y: 0},
			LengthMM:       38.0,
			WidthMM:        36.0,
			CornerRadiusMM: 6.0,
			DepthMM:        16.0,
			MountingHoles: []Point{
				{X: -160.0, Y: -10.0},
				{X: -160.0, Y: 10.0},
				{X: -140.0, Y: -10.0},
				{X: -140.0, Y: 10.0},
			},
		}
	}

	bridgeType := "tremolo"
	var pickupTypes []string
	secondTone := true
	if d.Hardware != nil {
		if d.Hardware.Bridge != "" {
			bridgeType = d.Hardware.Bridge
		}
		pickupTypes = d.Hardware.Pickups
		if d.Hardware.SecondTone != nil {
			secondTone = *d.Hardware.SecondTone
		}
	}
	if len(pickupTypes) == 0 {
		pickupTypes = []string{"single", "single", "single"}
	}
	if bridgeType == "tune-o-matic" && pocket.AngleDeg == 0 {
		pocket.AngleDeg = 3.5
	}
	if shape == "te" {
		pocket.HeelShape = "squared"
	} else {
		pocket.HeelShape = "rounded"
	}

	bridgeSpec := buildGHBridge(bridgeType, bridgeSaddleXMM, bodySpec.ThicknessMM)
	pickups := buildGHPickups(pickupTypes, shape)
	knobs, sw, jack, cavity := buildGHControls(shape, secondTone)

	notes := ""
	if d.Notes != nil {
		notes = d.Notes.Request
	}

	style := ""
	if p, ok := PresetForStyle(shape); ok {
		style = p.Style
	}

	return Spec{
		Name:       fmt.Sprintf("GuitarHub %s", strings.ToUpper(shape)),
		Style:      style,
		Handedness: handedness,
		Strings:    6,
		Body:       bodySpec,
		Neck: NeckSpec{
			Wood:              neckWood,
			FretboardWood:     boardWood,
			Scale:             ScaleSpec{LengthMM: scaleMM},
			FretCount:         fretCount,
			NutWidthMM:        nutWidthMM,
			EndWidthMM:        endWidthMM,
			FretboardRadiusMM: radiusMM,
			BoardOverhangMM:   DefaultBoardOverhangMM,
			FretSlotDepthMM:   2.0,
			Pocket:            pocket,
		},
		Bridge:        bridgeSpec,
		Pickups:       pickups,
		ControlCavity: cavity,
		Knobs:         knobs,
		Switch:        sw,
		Jack:          jack,
		Notes:         notes,
	}, nil
}

func validateGHDoc(d *ghDoc) error {
	fail := func(msg string, a ...any) error {
		return &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf(msg, a...),
			Err:  ErrInvalidSpec,
		}
	}
	checkNum := func(name, unit string, v, lo, hi float64) error {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < lo || v > hi {
			return fail("%s %v %s is outside the %v..%v %s limit; set %s within %v..%v %s.", name, v, unit, lo, hi, unit, name, lo, hi, unit)
		}
		return nil
	}
	if d.Version != 1 {
		return fail("document.version %d is outside the version 1 limit; set version to 1.", d.Version)
	}
	if d.Handedness != "" && d.Handedness != "right" && d.Handedness != "left" {
		return fail("document.handedness %q is outside right/left allowed values; set handedness to \"right\" or \"left\".", d.Handedness)
	}
	if d.Body != nil {
		if n := utf8.RuneCountInString(d.Body.Shape); n > docMaxName {
			return fail("body.shape length %d chars exceeds the %d-char limit; shorten body.shape.", n, docMaxName)
		}
		if len(d.Body.Prints) > docMaxPrints {
			return fail("body.prints count %d layers exceeds the %d-layer limit; remove extra print layers.", len(d.Body.Prints), docMaxPrints)
		}
		if o := d.Body.Outline; o != nil {
			if len(o.Points) < 3 || len(o.Points) > docMaxOutlinePoints {
				return fail("body.outline point count %d points is outside the 3..%d points limit; adjust outline point count.", len(o.Points), docMaxOutlinePoints)
			}
			for _, p := range o.Points {
				if err := checkNum("body.outline.x", "cm", p[0], docBodyMinX, docBodyMaxX); err != nil {
					return err
				}
				if err := checkNum("body.outline.z", "cm", p[1], docBodyMinZ, docBodyMaxZ); err != nil {
					return err
				}
			}
			if err := checkNum("body.outline.thickness", "cm", o.Thickness, 0, 10); err != nil {
				return err
			}
			if err := checkNum("body.outline.top", "cm", o.Top, -10, 10); err != nil {
				return err
			}
			if err := checkNum("body.outline.edge", "cm", o.Edge, 0, 5); err != nil {
				return err
			}
		}
	}
	if n := d.Neck; n != nil {
		if n.Scale != 0 {
			if err := checkNum("neck.scale", "cm", n.Scale, 20, 100); err != nil {
				return err
			}
		}
		if n.NutWidth != 0 {
			if err := checkNum("neck.nutWidth", "cm", n.NutWidth, 2, 8); err != nil {
				return err
			}
		}
		if n.EndWidth != 0 {
			if err := checkNum("neck.endWidth", "cm", n.EndWidth, 2, 10); err != nil {
				return err
			}
		}
		if n.Fretboard != nil {
			if n.Fretboard.Frets != 0 {
				if err := checkNum("neck.fretboard.frets", "frets", n.Fretboard.Frets, 12, 27); err != nil {
					return err
				}
				if n.Fretboard.Frets != math.Trunc(n.Fretboard.Frets) {
					return fail("neck.fretboard.frets %v frets violates the integer-fret limit; supply a whole number.", n.Fretboard.Frets)
				}
			}
			if n.Fretboard.Radius != 0 {
				if err := checkNum("neck.fretboard.radius", "cm", n.Fretboard.Radius, 5, 100); err != nil {
					return err
				}
			}
		}
		if h := n.HeadstockOutline; h != nil {
			if len(h.Points) < 3 || len(h.Points) > docMaxOutlinePoints {
				return fail("neck.headstockOutline point count %d points is outside the 3..%d points limit; adjust headstock point count.", len(h.Points), docMaxOutlinePoints)
			}
			for _, p := range h.Points {
				if err := checkNum("neck.headstockOutline.x", "cm", p[0], docHeadMinX, docHeadMaxX); err != nil {
					return err
				}
				if err := checkNum("neck.headstockOutline.z", "cm", p[1], docHeadMinZ, docHeadMaxZ); err != nil {
					return err
				}
			}
			if len(h.Seats) > docMaxSeats {
				return fail("neck.headstockOutline.seats count %d seats exceeds the %d-seat limit; reduce tuner seats.", len(h.Seats), docMaxSeats)
			}
		}
	}
	if h := d.Hardware; h != nil {
		if len(h.Pickups) > 3 {
			return fail("hardware.pickups count %d slots exceeds the 3-slot limit; remove extra pickups.", len(h.Pickups))
		}
		for i, p := range h.Pickups {
			switch p {
			case "single", "humbucker", "railway", "none":
			default:
				return fail("hardware.pickups[%d] %q is outside single/humbucker/railway/none allowed types; select a supported pickup.", i, p)
			}
		}
		if h.Bridge != "" && h.Bridge != "tremolo" && h.Bridge != "fixed" && h.Bridge != "tune-o-matic" {
			return fail("hardware.bridge %q is outside tremolo/fixed/tune-o-matic allowed types; select a supported bridge.", h.Bridge)
		}
	}
	if d.Notes != nil {
		if n := utf8.RuneCountInString(d.Notes.Request); n > docMaxNotes {
			return fail("notes.request length %d chars exceeds the %d-char limit; shorten request notes.", n, docMaxNotes)
		}
	}
	return nil
}

func checkDocKeys(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return walkDocKeys(dec, reflect.TypeOf(ghDoc{}))
}

func walkDocKeys(dec *json.Decoder, t reflect.Type) error {
	tok, err := dec.Token()
	if err != nil {
		if err == io.EOF {
			return &ValidationError{Code: CodeInvalidSpec, Msg: "document JSON is 0 bytes (minimum 2 bytes required for object); supply a JSON object.", Err: ErrInvalidSpec}
		}
		return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON token failed (%v) against valid JSON limits; fix JSON syntax.", err), Err: ErrInvalidSpec}
	}
	for t != nil && t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	switch v := tok.(type) {
	case string:
		if strings.ContainsRune(v, 0) {
			return &ValidationError{Code: CodeInvalidSpec, Msg: "document JSON string contains NUL byte (0x00, 0 permitted); remove NUL characters.", Err: ErrInvalidSpec}
		}
	case json.Delim:
		switch v {
		case '{':
			seen := map[string]bool{}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON key decode failed (%v) against valid JSON limits; fix JSON syntax.", err), Err: ErrInvalidSpec}
				}
				k, _ := kt.(string)
				if strings.ContainsRune(k, 0) {
					return &ValidationError{Code: CodeInvalidSpec, Msg: "document JSON key contains NUL byte (0x00, 0 permitted); remove NUL characters.", Err: ErrInvalidSpec}
				}
				folded := strings.ToLower(k)
				if seen[folded] {
					return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON key %q repeats an existing key (1 occurrence limit); remove duplicate key.", k), Err: ErrInvalidSpec}
				}
				seen[folded] = true
				var ft reflect.Type
				if t != nil && t.Kind() == reflect.Struct {
					ft = docFieldType(t, k)
					if ft == nil {
						return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON key %q is outside known schema fields (0 unknown keys allowed); fix key spelling or casing.", k), Err: ErrInvalidSpec}
					}
				}
				if err := walkDocKeys(dec, ft); err != nil {
					return err
				}
			}
			if _, err := dec.Token(); err != nil {
				return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON object closing failed (%v) against valid JSON limits; close object properly.", err), Err: ErrInvalidSpec}
			}
		case '[':
			var et reflect.Type
			if t != nil && (t.Kind() == reflect.Slice || t.Kind() == reflect.Array) {
				et = t.Elem()
			}
			for dec.More() {
				if err := walkDocKeys(dec, et); err != nil {
					return err
				}
			}
			if _, err := dec.Token(); err != nil {
				return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf("document JSON array closing failed (%v) against valid JSON limits; close array properly.", err), Err: ErrInvalidSpec}
			}
		}
	}
	return nil
}

func docFieldType(t reflect.Type, k string) reflect.Type {
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
		if name == k {
			return t.Field(i).Type
		}
	}
	return nil
}

func buildGHBridge(bridgeType string, saddleXMM, bodyThicknessMM float64) BridgeSpec {
	switch bridgeType {
	case "fixed":
		return BridgeSpec{
			Type:            "hardtail",
			Center:          Point{X: saddleXMM, Y: 0},
			LengthMM:        39.0,
			WidthMM:         73.0,
			CornerRadiusMM:  3.0,
			RouteDepthMM:    0,
			StringSpacingMM: 52.5,
			StringThrough:   true,
			Holes: []HoleSpec{
				{Name: "bridge-mount-bass", Center: Point{X: saddleXMM - 10, Y: -26}, DiameterMM: 3.0, DepthMM: 20.0},
				{Name: "bridge-mount-treble", Center: Point{X: saddleXMM - 10, Y: 26}, DiameterMM: 3.0, DepthMM: 20.0},
			},
		}
	case "tune-o-matic":
		return BridgeSpec{
			Type:            "tune-o-matic",
			Center:          Point{X: saddleXMM, Y: 0},
			LengthMM:        51.0,
			WidthMM:         86.0,
			CornerRadiusMM:  3.0,
			RouteDepthMM:    0,
			StringSpacingMM: 52.0,
			Holes: []HoleSpec{
				{Name: "tom-post-bass", Center: Point{X: saddleXMM, Y: -37}, DiameterMM: 11.0, DepthMM: 25.0},
				{Name: "tom-post-treble", Center: Point{X: saddleXMM, Y: 37}, DiameterMM: 11.0, DepthMM: 25.0},
			},
		}
	default: // "tremolo"
		rc := Point{X: saddleXMM - 6.0, Y: 0}
		return BridgeSpec{
			Type:            "vintage_trem",
			Center:          Point{X: saddleXMM, Y: 0},
			RouteCenter:     &rc,
			LengthMM:        42.0,
			WidthMM:         86.0,
			CornerRadiusMM:  3.0,
			RouteDepthMM:    0,
			StringSpacingMM: 52.5,
			Holes: []HoleSpec{
				{Name: "trem-post-bass", Center: Point{X: saddleXMM + 12, Y: -28}, DiameterMM: 10.0, DepthMM: 28.0},
				{Name: "trem-post-treble", Center: Point{X: saddleXMM + 12, Y: 28}, DiameterMM: 10.0, DepthMM: 28.0},
			},
		}
	}
}

func buildGHPickups(slots []string, shape string) []PickupSpec {
	slotNames := []string{"bridge", "middle", "neck"}
	singleX := []float64{-55.0, 0.0, 55.0}
	humbuckerX := []float64{-50.5, 0.0, 50.5}
	mountType := "direct"
	if shape == "st" || shape == "te" {
		mountType = "pickguard"
	} else if shape == "lp" {
		mountType = "ring"
	}

	var out []PickupSpec
	for i, kind := range slots {
		if kind == "" || kind == "none" {
			continue
		}
		name := fmt.Sprintf("slot-%d", i+1)
		if i < len(slotNames) {
			name = slotNames[i]
		}
		isHum := kind == "humbucker"
		slanted := !isHum && i == 0

		// Base fit centre from GuitarHub pickup.json (cm -> mm).
		baseX, baseY := -245.0, -1.0
		lengthMM, widthMM, depthMM := 18.0, 70.0, 20.0
		if isHum {
			baseX = -247.0
			lengthMM, widthMM, depthMM = 41.0, 81.0, 22.0
		}

		var dx, dy, rotY float64
		if i < 3 {
			if isHum {
				dx = humbuckerX[i]
			} else {
				dx = singleX[i]
			}
		}
		if slanted {
			dy = 39.5618
			rotY = -0.16619636
		}
		c, s := math.Cos(rotY), math.Sin(rotY)
		cx := baseX*c + baseY*s + dx
		cy := -baseX*s + baseY*c + dy
		angleDeg := -rotY * 180.0 / math.Pi

		out = append(out, PickupSpec{
			Slot:           name,
			Type:           kind,
			MountType:      mountType,
			Center:         Point{X: cx, Y: cy},
			LengthMM:       lengthMM,
			WidthMM:        widthMM,
			CornerRadiusMM: 4.0,
			DepthMM:        depthMM,
			AngleDeg:       angleDeg,
		})
	}
	return out
}

func buildGHControls(shape string, secondTone bool) ([]KnobSpec, *SwitchSpec, *JackSpec, ControlCavitySpec) {
	switch shape {
	case "te":
		knobs := []KnobSpec{
			{Name: "volume", Center: Point{X: -343.7, Y: 91.3}, HoleDiameterMM: 9.5, KnobDiameterMM: 19.0},
			{Name: "tone1", Center: Point{X: -406.7, Y: 91.4}, HoleDiameterMM: 9.5, KnobDiameterMM: 19.0},
		}
		if secondTone {
			knobs = append(knobs, KnobSpec{Name: "tone2", Center: Point{X: -375.2, Y: 91.4}, HoleDiameterMM: 9.5, KnobDiameterMM: 19.0})
		}
		sw := &SwitchSpec{Type: "blade", Center: Point{X: -300.0, Y: 91.3}, SlotLengthMM: 41.0, SlotWidthMM: 2.5, DepthMM: 35.0}
		jack := &JackSpec{Type: "edge", Center: Point{X: -430.0, Y: 135.0}, DiameterMM: 22.0, DepthMM: 35.0}
		cavity := ControlCavitySpec{DepthMM: 35.0, Access: "front", Side: "top"}
		return knobs, sw, jack, cavity
	case "lp":
		knobs := []KnobSpec{
			{Name: "volume", Center: Point{X: -388.0, Y: 78.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
			{Name: "tone1", Center: Point{X: -362.0, Y: 122.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
			{Name: "tone2", Center: Point{X: -448.0, Y: 78.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
			{Name: "tone3", Center: Point{X: -423.0, Y: 119.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
		}
		sw := &SwitchSpec{Type: "toggle", Center: Point{X: -153.0, Y: -76.0}, HoleDiameterMM: 12.5, DepthMM: 35.0}
		jack := &JackSpec{Type: "edge", Center: Point{X: -465.0, Y: 139.0}, DiameterMM: 22.0, DepthMM: 35.0}
		cavity := ControlCavitySpec{DepthMM: 38.0, Access: "rear", Side: "rear"}
		return knobs, sw, jack, cavity
	case "ex":
		knobs := []KnobSpec{
			{Name: "volume", Center: Point{X: -368.0, Y: 80.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0},
			{Name: "tone1", Center: Point{X: -400.0, Y: 76.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0},
		}
		if secondTone {
			knobs = append(knobs, KnobSpec{Name: "tone2", Center: Point{X: -386.0, Y: 110.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0})
		}
		sw := &SwitchSpec{Type: "toggle", Center: Point{X: -326.0, Y: 98.0}, HoleDiameterMM: 12.5, DepthMM: 35.0}
		jack := &JackSpec{Type: "edge", Center: Point{X: -430.0, Y: 120.0}, DiameterMM: 22.0, DepthMM: 35.0}
		cavity := ControlCavitySpec{DepthMM: 34.0, Access: "rear", Side: "rear"}
		return knobs, sw, jack, cavity
	case "v":
		knobs := []KnobSpec{
			{Name: "volume", Center: Point{X: -380.0, Y: 68.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0},
			{Name: "tone1", Center: Point{X: -363.1, Y: 107.1}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0},
		}
		if secondTone {
			knobs = append(knobs, KnobSpec{Name: "tone2", Center: Point{X: -405.4, Y: 102.2}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0})
		}
		sw := &SwitchSpec{Type: "toggle", Center: Point{X: -420.0, Y: 76.0}, HoleDiameterMM: 12.5, DepthMM: 35.0}
		jack := &JackSpec{Type: "edge", Center: Point{X: -500.0, Y: 187.0}, DiameterMM: 22.0, DepthMM: 35.0}
		cavity := ControlCavitySpec{DepthMM: 34.0, Access: "rear", Side: "rear"}
		return knobs, sw, jack, cavity
	default: // "st"
		knobs := []KnobSpec{
			{Name: "volume", Center: Point{X: -311.6, Y: 53.6}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
			{Name: "tone1", Center: Point{X: -332.3, Y: 92.6}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
		}
		if secondTone {
			knobs = append(knobs, KnobSpec{Name: "tone2", Center: Point{X: -361.1, Y: 125.9}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0})
		}
		sw := &SwitchSpec{Type: "blade", Center: Point{X: -288.4, Y: 95.6}, SlotLengthMM: 41.0, SlotWidthMM: 2.5, AngleDeg: -22.0, DepthMM: 35.0}
		jack := &JackSpec{Type: "face", Center: Point{X: -405.0, Y: 118.0}, DiameterMM: 22.0, DepthMM: 35.0}
		cavity := ControlCavitySpec{DepthMM: 35.0, Access: "front", Side: "top"}
		return knobs, sw, jack, cavity
	}
}

type cornerSpec struct {
	x, y, r float64
}

func roundedCornersCM(corners []cornerSpec, step float64) []Point {
	const cmToMM = 10.0
	n := len(corners)
	at := func(i int) cornerSpec { return corners[((i%n)+n)%n] }
	cut := func(i, j int) [2]float64 {
		c, d := at(i), at(j)
		l := math.Hypot(d.x-c.x, d.y-c.y)
		r := math.Min(c.r, l/2.5)
		return [2]float64{c.x + ((d.x-c.x)*r)/l, c.y + ((d.y-c.y)*r)/l}
	}
	var out []Point
	for i := 0; i < n; i++ {
		c := at(i)
		a, b := cut(i, i-1), cut(i, i+1)
		ts := []float64{0}
		if c.r > 0 {
			ts = []float64{0, 0.25, 0.5, 0.75}
		}
		for _, t := range ts {
			u := 1 - t
			out = append(out, Point{
				X: (u*u*a[0] + 2*u*t*c.x + t*t*b[0]) * cmToMM,
				Y: (u*u*a[1] + 2*u*t*c.y + t*t*b[1]) * cmToMM,
			})
		}
		e := cut(i+1, i)
		k := math.Max(1, math.Round(math.Hypot(e[0]-b[0], e[1]-b[1])/step))
		for s := 1.0; s < k; s++ {
			out = append(out, Point{
				X: (b[0] + ((e[0]-b[0])*s)/k) * cmToMM,
				Y: (b[1] + ((e[1]-b[1])*s)/k) * cmToMM,
			})
		}
	}
	return out
}

func cmPts(pairs ...[2]float64) []Point {
	out := make([]Point, len(pairs))
	for i, p := range pairs {
		out[i] = Point{X: p[0] * 10.0, Y: p[1] * 10.0}
	}
	return out
}

func defaultBodyOutline(shape string) (BodySpec, bool) {
	switch shape {
	case "st":
		return BodySpec{
			Shape: "st", ThicknessMM: 45.0, EdgeRadiusMM: 6.0, OutlineMode: "spline",
			Outline: cmPts(
				[2]float64{-48.6, -4.7}, [2]float64{-48.1, -8.4}, [2]float64{-46.1, -12.7}, [2]float64{-43.8, -14.9},
				[2]float64{-40.6, -16.2}, [2]float64{-36.8, -16.2}, [2]float64{-33.3, -15.4}, [2]float64{-23.3, -11.4},
				[2]float64{-19.8, -11.4}, [2]float64{-10.3, -14.2}, [2]float64{-6.1, -13.9}, [2]float64{-3.8, -12.9},
				[2]float64{-2.8, -11.7}, [2]float64{-3.1, -10.2}, [2]float64{-7.6, -9.4}, [2]float64{-8.6, -8.9},
				[2]float64{-10.6, -6.4}, [2]float64{-10.6, -4.2}, [2]float64{-8.8, -2.7}, [2]float64{-8.8, 2.3},
				[2]float64{-14.1, 2.6}, [2]float64{-15.1, 3.8}, [2]float64{-15.3, 6.3}, [2]float64{-14.8, 7.8},
				[2]float64{-13.3, 9.3}, [2]float64{-10.1, 10.1}, [2]float64{-9.1, 11.1}, [2]float64{-9.1, 11.8},
				[2]float64{-10.1, 13.1}, [2]float64{-12.3, 13.8}, [2]float64{-16.1, 13.6}, [2]float64{-21.1, 11.6},
				[2]float64{-24.3, 11.3}, [2]float64{-32.8, 15.1}, [2]float64{-36.8, 16.1}, [2]float64{-40.8, 16.1},
				[2]float64{-43.6, 15.1}, [2]float64{-45.8, 13.3}, [2]float64{-47.8, 9.8}, [2]float64{-48.6, 6.3},
			),
		}, true
	case "te":
		return BodySpec{
			Shape: "te", ThicknessMM: 44.5, EdgeRadiusMM: 4.0, OutlineMode: "spline",
			Outline: cmPts(
				[2]float64{-48.6, -4.6}, [2]float64{-47.9, -9.6}, [2]float64{-46.1, -12.8}, [2]float64{-44.1, -14.6},
				[2]float64{-40.4, -16.1}, [2]float64{-37.1, -16.1}, [2]float64{-33.9, -15.3}, [2]float64{-24.4, -11.3},
				[2]float64{-21.1, -11.6}, [2]float64{-16.1, -13.6}, [2]float64{-12.4, -13.8}, [2]float64{-10.1, -13.1},
				[2]float64{-8.9, -11.8}, [2]float64{-8.4, -10.3}, [2]float64{-8.6, -7.6}, [2]float64{-10.4, -4.1},
				[2]float64{-10.1, -3.1}, [2]float64{-8.6, -2.3}, [2]float64{-8.6, 2.4}, [2]float64{-13.6, 2.7},
				[2]float64{-15.1, 3.4}, [2]float64{-15.9, 4.7}, [2]float64{-15.4, 6.9}, [2]float64{-13.9, 8.4},
				[2]float64{-10.1, 9.7}, [2]float64{-9.1, 10.7}, [2]float64{-9.1, 12.2}, [2]float64{-9.6, 12.9},
				[2]float64{-12.6, 13.9}, [2]float64{-16.9, 13.4}, [2]float64{-21.9, 11.4}, [2]float64{-24.9, 11.4},
				[2]float64{-31.4, 14.4}, [2]float64{-35.9, 15.9}, [2]float64{-39.6, 16.2}, [2]float64{-43.6, 14.9},
				[2]float64{-45.6, 13.4}, [2]float64{-47.9, 9.7}, [2]float64{-48.6, 4.4},
			),
		}, true
	case "lp":
		return BodySpec{
			Shape: "lp", ThicknessMM: 50.0, EdgeRadiusMM: 5.0, OutlineMode: "spline",
			Outline: cmPts(
				[2]float64{-10.5, 2.7}, [2]float64{-12.2, 2.8}, [2]float64{-13.2, 2.9}, [2]float64{-14.4, 3.2},
				[2]float64{-15.3, 3.9}, [2]float64{-16.0, 5.0}, [2]float64{-16.1, 7.0}, [2]float64{-15.7, 8.0},
				[2]float64{-14.3, 9.3}, [2]float64{-13.5, 10.0}, [2]float64{-13.6, 10.8}, [2]float64{-14.6, 11.4},
				[2]float64{-15.6, 11.6}, [2]float64{-16.8, 11.5}, [2]float64{-17.8, 11.3}, [2]float64{-19.1, 10.8},
				[2]float64{-20.0, 10.4}, [2]float64{-21.0, 9.9}, [2]float64{-22.6, 9.3}, [2]float64{-24.5, 9.0},
				[2]float64{-25.2, 9.2}, [2]float64{-26.3, 9.8}, [2]float64{-27.1, 10.5}, [2]float64{-28.3, 11.5},
				[2]float64{-29.3, 12.4}, [2]float64{-29.9, 12.9}, [2]float64{-30.9, 13.7}, [2]float64{-32.3, 14.7},
				[2]float64{-33.9, 15.5}, [2]float64{-35.3, 16.0}, [2]float64{-36.4, 16.3}, [2]float64{-37.5, 16.5},
				[2]float64{-38.8, 16.6}, [2]float64{-40.6, 16.5}, [2]float64{-42.1, 16.3}, [2]float64{-43.5, 15.9},
				[2]float64{-44.7, 15.4}, [2]float64{-45.8, 14.9}, [2]float64{-46.8, 14.2}, [2]float64{-47.9, 13.3},
				[2]float64{-49.3, 11.8}, [2]float64{-50.5, 10.2}, [2]float64{-51.2, 8.8}, [2]float64{-51.7, 7.7},
				[2]float64{-52.1, 6.5}, [2]float64{-52.4, 5.0}, [2]float64{-52.7, 3.5}, [2]float64{-52.8, 2.3},
				[2]float64{-52.8, 1.3}, [2]float64{-52.8, -0.2}, [2]float64{-52.8, -1.5}, [2]float64{-52.7, -2.7},
				[2]float64{-52.6, -3.8}, [2]float64{-52.4, -5.2}, [2]float64{-52.2, -6.4}, [2]float64{-51.8, -7.7},
				[2]float64{-51.2, -9.0}, [2]float64{-50.5, -10.2}, [2]float64{-49.8, -11.3}, [2]float64{-48.4, -12.9},
				[2]float64{-47.1, -14.0}, [2]float64{-46.3, -14.6}, [2]float64{-45.6, -14.9}, [2]float64{-44.3, -15.5},
				[2]float64{-42.6, -16.1}, [2]float64{-40.6, -16.4}, [2]float64{-38.7, -16.5}, [2]float64{-37.2, -16.4},
				[2]float64{-35.9, -16.1}, [2]float64{-34.9, -15.9}, [2]float64{-33.3, -15.2}, [2]float64{-31.8, -14.3},
				[2]float64{-31.0, -13.8}, [2]float64{-30.4, -13.3}, [2]float64{-29.2, -12.4}, [2]float64{-28.3, -11.6},
				[2]float64{-27.1, -10.6}, [2]float64{-25.9, -9.8}, [2]float64{-24.7, -9.4}, [2]float64{-23.3, -9.5},
				[2]float64{-22.2, -9.8}, [2]float64{-20.8, -10.4}, [2]float64{-19.1, -11.2}, [2]float64{-17.8, -11.7},
				[2]float64{-16.5, -11.9}, [2]float64{-15.3, -11.9}, [2]float64{-14.3, -11.7}, [2]float64{-13.0, -11.2},
				[2]float64{-11.9, -10.3}, [2]float64{-10.9, -9.3}, [2]float64{-10.0, -7.5}, [2]float64{-9.5, -6.1},
				[2]float64{-9.2, -4.5}, [2]float64{-9.1, -3.3}, [2]float64{-9.0, -2.3}, [2]float64{-9.0, -0.3},
				[2]float64{-9.0, 1.8}, [2]float64{-9.0, 2.7},
			),
		}, true
	case "ex":
		return BodySpec{
			Shape: "ex", ThicknessMM: 44.0, EdgeRadiusMM: 3.0, OutlineMode: "spline",
			Outline: roundedCornersCM([]cornerSpec{
				{-12.05, 3.2, 0}, {-12.95, 4.4, 0.8}, {-11.65, 6.6, 1.6}, {-2.65, 18.0, 1.0}, {-27.35, 10.6, 1.0},
				{-40.75, 16.4, 0.8}, {-44.65, 10.9, 6}, {-48.35, 3.0, 6}, {-51.55, -5.8, 6}, {-53.55, -14.0, 4},
				{-54.25, -19.8, 0.9}, {-26.35, -6.6, 1.2}, {-14.95, -8.4, 1.0}, {-12.05, -3.2, 0},
			}, 1.5),
		}, true
	case "v":
		return BodySpec{
			Shape: "v", ThicknessMM: 44.0, EdgeRadiusMM: 3.0, OutlineMode: "spline",
			Outline: roundedCornersCM([]cornerSpec{
				{-12.3, 2.9, 0}, {-13.4, 4.2, 1.5}, {-14.4, 6.1, 0.6}, {-58.1, 21.9, 1.4}, {-60.6, 19.4, 1.4},
				{-41.4, 0, 2.2}, {-60.6, -19.4, 1.4}, {-58.1, -21.9, 1.4}, {-14.4, -6.1, 0.6}, {-13.4, -4.2, 1.5},
				{-12.3, -2.9, 0},
			}, 1.5),
		}, true
	default:
		return BodySpec{}, false
	}
}
