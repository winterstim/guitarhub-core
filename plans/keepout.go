package plans

import (
	"errors"
	"fmt"

	"github.com/winterstim/guitarhub-core/outline"
)

// Typed sentinel errors and stable machine-readable codes matching GuitarHub's
// document validator.
var (
	ErrInvalidSpec              = errors.New("invalid guitar spec")
	ErrOutlineSelfIntersects    = errors.New("body outline crosses itself")
	ErrOutlineEntersHardware    = errors.New("body outline enters hardware keep-out zone")
	ErrRouteOutsideOutline      = errors.New("route or hole violates body outline edge margin")
	ErrRoutesTooClose           = errors.New("routes violate minimum wood web or floor thickness")
	ErrFloydBodyTooThin         = errors.New("body too thin for recessed Floyd Rose tremolo")
	ErrPickupTooShallow         = errors.New("pickup cavity shallower than required pickup depth")
	ErrIncompatibleNeckHeel     = errors.New("incompatible neck heel and pocket geometry")
	ErrScaleMismatch            = errors.New("neck scale does not match body bridge scale")
	ErrPickguardP90VolCollision = errors.New("pickguard bridge P90 conflicts with Volume 1 pot")
	ErrPotShaftTooShort         = errors.New("short-shaft pot incompatible with rear-routed wood ceiling")
	ErrMissingNeckAngle         = errors.New("high-deck bridge requires neck pocket angle or shim")
	ErrFretToleranceDrift       = errors.New("fret slot cumulative tolerance exceeds 0.13 mm")
)

const (
	CodeInvalidSpec              = "invalid_spec"
	CodeOutlineSelfIntersects    = "outline_self_intersects"
	CodeOutlineEntersHardware    = "outline_enters_hardware"
	CodeRouteOutsideOutline      = "route_outside_outline"
	CodeRoutesTooClose           = "routes_too_close"
	CodeFloydBodyTooThin         = "floyd_body_too_thin"
	CodePickupTooShallow         = "pickup_too_shallow"
	CodeIncompatibleNeckHeel     = "incompatible_neck_heel"
	CodeScaleMismatch            = "scale_mismatch"
	CodePickguardP90VolCollision = "pickguard_p90_volume_collision"
	CodePotShaftTooShort         = "pot_shaft_too_short"
	CodeMissingNeckAngle         = "missing_neck_angle"
	CodeFretToleranceDrift       = "fret_tolerance_drift"
)

// ValidationError is returned when a spec, outline, or route fails geometry,
// keep-out, edge-margin, or web/floor validation. It supports both errors.Is
// (against the sentinel Err* values) and errors.As (to inspect Code, Layer,
// Element, OtherLayer, OtherElement, GapMM, Zone, and BodyShape).
type ValidationError struct {
	Code         string
	Layer        string
	Element      string
	OtherLayer   string
	OtherElement string
	GapMM        float64
	Zone         string
	BodyShape    string
	Msg          string
	Err          error
}

func (e *ValidationError) Error() string { return e.Msg }
func (e *ValidationError) Unwrap() error { return e.Err }

// KeepoutZone is a hardware clearance region on the body's top face in mm.
// A body outline must cover every applicable zone in full.
type KeepoutZone struct {
	ID       string  `json:"id"`
	IsCircle bool    `json:"isCircle,omitempty"`
	MinX     float64 `json:"minX,omitempty"`
	MinY     float64 `json:"minY,omitempty"`
	MaxX     float64 `json:"maxX,omitempty"`
	MaxY     float64 `json:"maxY,omitempty"`
	Center   Point   `json:"center,omitempty"`
	RadiusMM float64 `json:"radiusMM,omitempty"`
}

const cmToMM = 10.0

// zoneToMM converts a zone of the shared outline rules, in centimetres, to
// the millimetre frame of the plans.
func zoneToMM(z outline.Zone) KeepoutZone {
	if z.Shape.IsCircle {
		c := z.Shape.Circle
		return KeepoutZone{ID: z.ID, IsCircle: true, Center: Point{X: c[0] * cmToMM, Y: c[1] * cmToMM}, RadiusMM: c[2] * cmToMM}
	}
	r := z.Shape.Rect
	return KeepoutZone{ID: z.ID, MinX: r[0] * cmToMM, MinY: r[1] * cmToMM, MaxX: r[2] * cmToMM, MaxY: r[3] * cmToMM}
}

// KeepoutZonesForBody returns a copy of the standard hardware keep-out zones
// (in mm) for the given GuitarHub body shape id ("st", "te", "lp", "ex", "v").
// Returns nil for custom or unmapped body shapes.
func KeepoutZonesForBody(shape string) []KeepoutZone {
	src := outline.Zones(shape)
	if len(src) == 0 {
		return nil
	}
	out := make([]KeepoutZone, len(src))
	for i, z := range src {
		out[i] = zoneToMM(z)
	}
	return out
}

// CoversZone reports whether the closed outline polygon covers zone z in full,
// matching GuitarHub's coversShape semantics.
func CoversZone(poly []Point, z KeepoutZone) bool {
	cm := make([]outline.Point, len(poly))
	for i, p := range poly {
		cm[i] = outline.Point{p.X / cmToMM, p.Y / cmToMM}
	}
	var shape outline.Shape
	if z.IsCircle {
		shape = outline.Shape{IsCircle: true, Circle: [3]float64{z.Center.X / cmToMM, z.Center.Y / cmToMM, z.RadiusMM / cmToMM}}
	} else {
		shape = outline.Shape{Rect: [4]float64{z.MinX / cmToMM, z.MinY / cmToMM, z.MaxX / cmToMM, z.MaxY / cmToMM}}
	}
	return outline.Covers(cm, shape)
}

// ValidateOutline checks that poly is a valid, non-self-intersecting closed
// polygon that covers all standard keep-out zones for bodyShape plus any
// extraZones.
func ValidateOutline(poly []Point, bodyShape string, extraZones []KeepoutZone) error {
	if len(poly) < 3 {
		return &ValidationError{
			Code:      CodeInvalidSpec,
			BodyShape: bodyShape,
			Msg:       fmt.Sprintf("body-outline has %d points, below the 3-point minimum limit; add outline points.", len(poly)),
			Err:       ErrInvalidSpec,
		}
	}
	if !pointsFinite(poly) {
		return &ValidationError{
			Code:      CodeInvalidSpec,
			BodyShape: bodyShape,
			Msg:       "body-outline contains non-finite coordinates outside finite limits; provide finite mm coordinates.",
			Err:       ErrInvalidSpec,
		}
	}
	if SelfIntersects(poly) {
		return &ValidationError{
			Code:      CodeOutlineSelfIntersects,
			BodyShape: bodyShape,
			Msg:       "body-outline crosses itself with 0.00 mm minimum separation limit; untangle intersecting edges.",
			Err:       ErrOutlineSelfIntersects,
		}
	}
	if area := PolygonArea(poly); area <= 1e-3 {
		return &ValidationError{
			Code:      CodeInvalidSpec,
			BodyShape: bodyShape,
			Msg:       fmt.Sprintf("body-outline area %.4f mm^2 is at or below the 0.0010 mm^2 minimum limit; provide a non-degenerate polygon.", area),
			Err:       ErrInvalidSpec,
		}
	}

	checkZones := func(zs []KeepoutZone) error {
		for _, z := range zs {
			if !CoversZone(poly, z) {
				return &ValidationError{
					Code:      CodeOutlineEntersHardware,
					Zone:      z.ID,
					BodyShape: bodyShape,
					Msg:       fmt.Sprintf("body-outline cuts keep-out zone %s on %s body (0.00 mm intrusion limit); expand the outline outside %s.", z.ID, bodyShape, z.ID),
					Err:       ErrOutlineEntersHardware,
				}
			}
		}
		return nil
	}

	if err := checkZones(KeepoutZonesForBody(bodyShape)); err != nil {
		return err
	}
	return checkZones(extraZones)
}

// ViolatedKeepoutZones lists every keep-out zone ID for bodyShape (plus
// extraZones) that poly does not cover in full.
func ViolatedKeepoutZones(poly []Point, bodyShape string, extraZones []KeepoutZone) []string {
	var ids []string
	for _, z := range KeepoutZonesForBody(bodyShape) {
		if !CoversZone(poly, z) {
			ids = append(ids, z.ID)
		}
	}
	for _, z := range extraZones {
		if !CoversZone(poly, z) {
			ids = append(ids, z.ID)
		}
	}
	return ids
}
