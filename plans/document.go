package plans

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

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

	shape, bodySpec, err := documentBody(d.Body)
	if err != nil {
		return Spec{}, err
	}

	handedness := handednessRight
	if d.Handedness != "" {
		handedness = d.Handedness
	}

	neck := documentNeck(d.Neck)
	scaleMM, fretCount := neck.Scale.LengthMM, neck.FretCount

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

	bridgeType, pickupTypes, secondTone := documentHardware(d.Hardware, shape, &pocket)

	neck.Pocket = pocket
	bridgeSpec := buildGHBridge(bridgeType, bridgeSaddleXMM)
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
		Name:          fmt.Sprintf("GuitarHub %s", strings.ToUpper(shape)),
		Style:         style,
		Handedness:    handedness,
		Strings:       6,
		Body:          bodySpec,
		Neck:          neck,
		Bridge:        bridgeSpec,
		Pickups:       pickups,
		ControlCavity: cavity,
		Knobs:         knobs,
		Switch:        sw,
		Jack:          jack,
		Notes:         notes,
	}, nil
}

func documentNeck(n *ghNeck) NeckSpec {
	neck := NeckSpec{Wood: "maple", FretboardWood: "rosewood", Scale: ScaleSpec{LengthMM: 649}, FretCount: 22, NutWidthMM: 44.1, EndWidthMM: 56.7, FretboardRadiusMM: 241, BoardOverhangMM: DefaultBoardOverhangMM, FretSlotDepthMM: 2}
	if n == nil {
		return neck
	}
	if n.Wood != "" {
		neck.Wood = n.Wood
	}
	if n.Scale > 0 {
		neck.Scale.LengthMM = n.Scale * 10
	}
	if n.NutWidth > 0 {
		neck.NutWidthMM = n.NutWidth * 10
	}
	if n.EndWidth > 0 {
		neck.EndWidthMM = n.EndWidth * 10
	}
	if n.Fretboard != nil {
		applyDocumentFretboard(&neck, n.Fretboard)
	}
	return neck
}

func applyDocumentFretboard(neck *NeckSpec, board *ghFretboard) {
	if board.Wood != "" {
		neck.FretboardWood = board.Wood
	}
	if board.Frets > 0 {
		neck.FretCount = int(board.Frets)
	}
	if board.Radius > 0 {
		neck.FretboardRadiusMM = board.Radius * 10
	}
}

func documentBody(body *ghBody) (string, BodySpec, error) {
	const cmToMM = 10.0
	shape := "st"
	wood := "alder"
	if body != nil {
		if body.Shape != "" {
			shape = body.Shape
		}
		if body.Wood != "" {
			wood = body.Wood
		}
	}

	bodySpec, ok := defaultBodyOutline(shape)
	if !ok {
		return "", BodySpec{}, &ValidationError{
			Code:      CodeInvalidSpec,
			BodyShape: shape,
			Msg:       fmt.Sprintf("body.shape %q is outside the st/te/lp/ex/v preset limit; choose a supported GuitarHub shape.", shape),
			Err:       ErrInvalidSpec,
		}
	}
	bodySpec.Wood = wood

	if body != nil && body.Outline != nil {
		pts := make([]Point, len(body.Outline.Points))
		for i, p := range body.Outline.Points {
			pts[i] = Point{X: p[0] * cmToMM, Y: p[1] * cmToMM}
		}
		bodySpec.Outline = pts
		if body.Outline.Thickness > 0 {
			bodySpec.ThicknessMM = body.Outline.Thickness * cmToMM
		}
		if body.Outline.Edge > 0 {
			bodySpec.EdgeRadiusMM = body.Outline.Edge * cmToMM
		}
	}

	return shape, bodySpec, nil
}

func documentHardware(hardware *ghHard, shape string, pocket *NeckPocketSpec) (string, []string, bool) {
	bridgeType := bridgeTremolo
	var pickupTypes []string
	secondTone := true
	if hardware != nil {
		if hardware.Bridge != "" {
			bridgeType = hardware.Bridge
		}
		pickupTypes = hardware.Pickups
		if hardware.SecondTone != nil {
			secondTone = *hardware.SecondTone
		}
	}
	if len(pickupTypes) == 0 {
		pickupTypes = []string{pickupSingle, pickupSingle, pickupSingle}
	}
	if bridgeType == bridgeTuneOMatic && pocket.AngleDeg == 0 {
		pocket.AngleDeg = 3.5
	}
	if shape == "te" {
		pocket.HeelShape = heelSquared
	} else {
		pocket.HeelShape = heelRounded
	}

	return bridgeType, pickupTypes, secondTone
}
