package plans

import (
	"fmt"
	"math"
	"unicode/utf8"
)

func validateGHDoc(d *ghDoc) error {
	if d.Version != 1 {
		return docInvalid("document.version %d is outside the version 1 limit; set version to 1.", d.Version)
	}
	if d.Handedness != "" && d.Handedness != handednessRight && d.Handedness != "left" {
		return docInvalid("document.handedness %q is outside right/left allowed values; set handedness to \"right\" or \"left\".", d.Handedness)
	}
	if err := validateDocBody(d); err != nil {
		return err
	}
	if err := validateDocNeck(d); err != nil {
		return err
	}
	if err := validateDocHardware(d); err != nil {
		return err
	}
	if d.Notes != nil {
		if n := utf8.RuneCountInString(d.Notes.Request); n > docMaxNotes {
			return docInvalid("notes.request length %d chars exceeds the %d-char limit; shorten request notes.", n, docMaxNotes)
		}
	}
	return nil
}

func validateDocBody(d *ghDoc) error {
	if d.Body == nil {
		return nil
	}

	if n := utf8.RuneCountInString(d.Body.Shape); n > docMaxName {
		return docInvalid("body.shape length %d chars exceeds the %d-char limit; shorten body.shape.", n, docMaxName)
	}
	if len(d.Body.Prints) > docMaxPrints {
		return docInvalid("body.prints count %d layers exceeds the %d-layer limit; remove extra print layers.", len(d.Body.Prints), docMaxPrints)
	}
	if err := validateDocBodyOutline(d); err != nil {
		return err
	}

	return nil
}

func validateDocNeck(d *ghDoc) error {
	n := d.Neck
	if n == nil {
		return nil
	}

	if n.Scale != 0 {
		if err := checkDocNumber("neck.scale", "cm", n.Scale, 20, 100); err != nil {
			return err
		}
	}
	if n.NutWidth != 0 {
		if err := checkDocNumber("neck.nutWidth", "cm", n.NutWidth, 2, 8); err != nil {
			return err
		}
	}
	if n.EndWidth != 0 {
		if err := checkDocNumber("neck.endWidth", "cm", n.EndWidth, 2, 10); err != nil {
			return err
		}
	}
	if err := validateDocFretboard(n); err != nil {
		return err
	}
	if err := validateDocHeadstock(n); err != nil {
		return err
	}

	return nil
}

func validateDocHardware(d *ghDoc) error {
	if h := d.Hardware; h != nil {
		if len(h.Pickups) > 3 {
			return docInvalid("hardware.pickups count %d slots exceeds the 3-slot limit; remove extra pickups.", len(h.Pickups))
		}
		for i, p := range h.Pickups {
			switch p {
			case pickupSingle, "humbucker", "railway", "none":
			default:
				return docInvalid("hardware.pickups[%d] %q is outside single/humbucker/railway/none allowed types; select a supported pickup.", i, p)
			}
		}
		if h.Bridge != "" && h.Bridge != bridgeTremolo && h.Bridge != "fixed" && h.Bridge != bridgeTuneOMatic {
			return docInvalid("hardware.bridge %q is outside tremolo/fixed/tune-o-matic allowed types; select a supported bridge.", h.Bridge)
		}
	}
	return nil
}

func docInvalid(msg string, args ...any) error {
	return &ValidationError{Code: CodeInvalidSpec, Msg: fmt.Sprintf(msg, args...), Err: ErrInvalidSpec}
}

func checkDocNumber(name, unit string, v, lo, hi float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < lo || v > hi {
		return docInvalid("%s %v %s is outside the %v..%v %s limit; set %s within %v..%v %s.", name, v, unit, lo, hi, unit, name, lo, hi, unit)
	}
	return nil
}

func validateDocBodyOutline(d *ghDoc) error {
	o := d.Body.Outline
	if o == nil {
		return nil
	}

	if len(o.Points) < 3 || len(o.Points) > docMaxOutlinePoints {
		return docInvalid("body.outline point count %d points is outside the 3..%d points limit; adjust outline point count.", len(o.Points), docMaxOutlinePoints)
	}
	for _, p := range o.Points {
		if err := checkDocNumber("body.outline.x", "cm", p[0], docBodyMinX, docBodyMaxX); err != nil {
			return err
		}
		if err := checkDocNumber("body.outline.z", "cm", p[1], docBodyMinZ, docBodyMaxZ); err != nil {
			return err
		}
	}
	if err := checkDocNumber("body.outline.thickness", "cm", o.Thickness, 0, 10); err != nil {
		return err
	}
	if err := checkDocNumber("body.outline.top", "cm", o.Top, -10, 10); err != nil {
		return err
	}
	if err := checkDocNumber("body.outline.edge", "cm", o.Edge, 0, 5); err != nil {
		return err
	}

	return nil
}

func validateDocFretboard(n *ghNeck) error {
	if n.Fretboard == nil {
		return nil
	}

	if n.Fretboard.Frets != 0 {
		if err := checkDocNumber("neck.fretboard.frets", "frets", n.Fretboard.Frets, 12, 27); err != nil {
			return err
		}
		if n.Fretboard.Frets != math.Trunc(n.Fretboard.Frets) {
			return docInvalid("neck.fretboard.frets %v frets violates the integer-fret limit; supply a whole number.", n.Fretboard.Frets)
		}
	}
	if n.Fretboard.Radius != 0 {
		if err := checkDocNumber("neck.fretboard.radius", "cm", n.Fretboard.Radius, 5, 100); err != nil {
			return err
		}
	}

	return nil
}

func validateDocHeadstock(n *ghNeck) error {
	if h := n.HeadstockOutline; h != nil {
		if len(h.Points) < 3 || len(h.Points) > docMaxOutlinePoints {
			return docInvalid("neck.headstockOutline point count %d points is outside the 3..%d points limit; adjust headstock point count.", len(h.Points), docMaxOutlinePoints)
		}
		for _, p := range h.Points {
			if err := checkDocNumber("neck.headstockOutline.x", "cm", p[0], docHeadMinX, docHeadMaxX); err != nil {
				return err
			}
			if err := checkDocNumber("neck.headstockOutline.z", "cm", p[1], docHeadMinZ, docHeadMaxZ); err != nil {
				return err
			}
		}
		if len(h.Seats) > docMaxSeats {
			return docInvalid("neck.headstockOutline.seats count %d seats exceeds the %d-seat limit; reduce tuner seats.", len(h.Seats), docMaxSeats)
		}
	}
	return nil
}
