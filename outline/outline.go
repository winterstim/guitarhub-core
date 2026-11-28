// Package outline checks a guitar body outline against the rules a buildable
// body must meet: it may not cross itself, and it must contain every hardware
// keep-out zone of its body in full. Coordinates are in centimetres, X along
// the neck and Z across the body, the frame the web editor uses.
//
// The TypeScript package in ts/outline implements the same rules; both test
// suites read spec/keepout-vectors.json, so the two cannot drift apart.
package outline

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync"

	"github.com/winterstim/guitarhub-core/spec"
)

// Point is a control point of the closed outline: X, then Z.
type Point [2]float64

// Codes of a refused outline, stable for API clients.
const (
	CodeTooFewPoints   = "outline_too_few_points"
	CodeNotFinite      = "outline_not_finite"
	CodeSelfIntersects = "outline_self_intersects"
	CodeEntersHardware = "outline_enters_hardware"
)

// Error is an outline the rules refuse, with a code a client can act on.
// Zone names the first keep-out zone cut, when the code is CodeEntersHardware.
type Error struct {
	Code string
	Zone string
	Msg  string
}

func (e *Error) Error() string { return e.Msg }

// Shape is a keep-out zone: a rectangle [minX, minZ, maxX, maxZ] or, when
// IsCircle is set, a circle [centreX, centreZ, radius]. The margin is already
// included.
type Shape struct {
	Rect     [4]float64
	Circle   [3]float64
	IsCircle bool
}

func (s *Shape) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) > 0 && b[0] == '[' {
		return json.Unmarshal(b, &s.Rect)
	}
	var c struct {
		Circle *[3]float64 `json:"circle"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return err
	}
	if c.Circle == nil {
		return errors.New("keep-out zone is neither a rectangle nor a circle")
	}
	s.Circle, s.IsCircle = *c.Circle, true
	return nil
}

// Zone is one piece of hardware the outline must contain.
type Zone struct {
	ID    string
	Shape Shape
}

type zoneFile struct {
	PickupsBridge []Shape `json:"pickups_bridge"`
	Bodies        map[string]struct {
		Knobs  []Shape `json:"knobs"`
		Switch Shape   `json:"switch"`
		Neck   Shape   `json:"neck"`
	} `json:"bodies"`
}

var (
	zonesOnce   sync.Once
	zonesByBody map[string][]Zone
)

func loadZones() {
	var f zoneFile
	if err := json.Unmarshal(spec.KeepoutZones, &f); err != nil {
		// The file is embedded at build time; a bad file is a programming error.
		panic("keepout-zones.json: " + err.Error())
	}
	zonesByBody = make(map[string][]Zone, len(f.Bodies))
	for name, b := range f.Bodies {
		zs := make([]Zone, 0, len(f.PickupsBridge)+len(b.Knobs)+2)
		for i, s := range f.PickupsBridge {
			id := fmt.Sprintf("pickup-%d", i+1)
			if i == len(f.PickupsBridge)-1 {
				id = "bridge"
			}
			zs = append(zs, Zone{id, s})
		}
		for i, s := range b.Knobs {
			zs = append(zs, Zone{fmt.Sprintf("knob-%d", i+1), s})
		}
		zonesByBody[name] = append(zs, Zone{"switch", b.Switch}, Zone{"neck-pocket", b.Neck})
	}
}

// Zones returns the keep-out zones of a body ("st", "te", "lp", "ex", "v") in
// a fixed order, or nil for a body without a hardware layout. The slice is
// shared; callers must not modify it.
func Zones(body string) []Zone {
	zonesOnce.Do(loadZones)
	return zonesByBody[body]
}

// Check returns nil for a buildable outline of the given body, or an *Error
// naming the first rule it breaks.
func Check(points []Point, body string) error {
	if len(points) < 3 {
		return &Error{Code: CodeTooFewPoints, Msg: fmt.Sprintf("outline has %d points, needs at least 3", len(points))}
	}
	for _, p := range points {
		if math.IsNaN(p[0]) || math.IsNaN(p[1]) || math.IsInf(p[0], 0) || math.IsInf(p[1], 0) {
			return &Error{Code: CodeNotFinite, Msg: "outline has a coordinate that is not a finite number"}
		}
	}
	if SelfIntersects(points) {
		return &Error{Code: CodeSelfIntersects, Msg: "outline crosses itself"}
	}
	if z := FirstUncovered(points, Zones(body)); z != "" {
		return &Error{Code: CodeEntersHardware, Zone: z, Msg: fmt.Sprintf("outline cuts into the %s hardware zone", z)}
	}
	return nil
}

// FirstUncovered names the first zone the outline does not contain in full,
// or returns "" when it contains them all.
func FirstUncovered(points []Point, zones []Zone) string {
	for _, z := range zones {
		if !Covers(points, z.Shape) {
			return z.ID
		}
	}
	return ""
}

// Covers reports whether the closed outline contains the shape in full. For a
// rectangle no edge may pass through its interior; for a circle no edge may
// come within its radius. Either way the shape then lies wholly on one side,
// and its centre decides which.
func Covers(points []Point, s Shape) bool {
	n := len(points)
	if n < 3 {
		return false
	}
	if s.IsCircle {
		c := Point{s.Circle[0], s.Circle[1]}
		for i := range n {
			if segmentDistance(c, points[i], points[(i+1)%n]) < s.Circle[2] {
				return false
			}
		}
		return inside(c, points)
	}
	for i := range n {
		if segmentCrossesInterior(points[i], points[(i+1)%n], s.Rect) {
			return false
		}
	}
	return inside(Point{(s.Rect[0] + s.Rect[2]) / 2, (s.Rect[1] + s.Rect[3]) / 2}, points)
}

// SelfIntersects reports whether two non-adjacent edges of the closed outline
// cross or touch.
func SelfIntersects(points []Point) bool {
	n := len(points)
	if n < 4 {
		return false
	}
	for i := range n {
		a, b := points[i], points[(i+1)%n]
		for j := i + 2; j < n; j++ {
			if i == 0 && j == n-1 {
				continue
			}
			if segmentsTouch(a, b, points[j], points[(j+1)%n]) {
				return true
			}
		}
	}
	return false
}

// segmentCrossesInterior is Liang-Barsky clipping against the rectangle shrunk
// by eps, so an edge lying on a side (the neck wall on the pocket) passes.
func segmentCrossesInterior(a, b Point, r [4]float64) bool {
	const eps = 1e-6
	x0, z0, x1, z1 := r[0]+eps, r[1]+eps, r[2]-eps, r[3]-eps
	dx, dz := b[0]-a[0], b[1]-a[1]
	t0, t1 := 0.0, 1.0
	clip := func(p, q float64) bool {
		if p == 0 {
			return q >= 0
		}
		t := q / p
		if p < 0 {
			if t > t1 {
				return false
			}
			t0 = math.Max(t0, t)
		} else {
			if t < t0 {
				return false
			}
			t1 = math.Min(t1, t)
		}
		return true
	}
	return clip(-dx, a[0]-x0) && clip(dx, x1-a[0]) && clip(-dz, a[1]-z0) && clip(dz, z1-a[1]) && t1-t0 > 1e-9
}

func segmentDistance(p, a, b Point) float64 {
	dx, dz := b[0]-a[0], b[1]-a[1]
	len2 := dx*dx + dz*dz
	t := 0.0
	if len2 > 0 {
		t = math.Max(0, math.Min(1, ((p[0]-a[0])*dx+(p[1]-a[1])*dz)/len2))
	}
	return math.Hypot(a[0]+dx*t-p[0], a[1]+dz*t-p[1])
}

// inside is the even-odd rule on the closed polygon.
func inside(p Point, poly []Point) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a[1] > p[1]) != (b[1] > p[1]) && p[0] < (b[0]-a[0])*(p[1]-a[1])/(b[1]-a[1])+a[0] {
			in = !in
		}
	}
	return in
}

func cross(a, b, c Point) float64 {
	return (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
}

func onSegment(p, a, b Point) bool {
	const eps = 1e-9
	return p[0] >= math.Min(a[0], b[0])-eps && p[0] <= math.Max(a[0], b[0])+eps &&
		p[1] >= math.Min(a[1], b[1])-eps && p[1] <= math.Max(a[1], b[1])+eps
}

// segmentsTouch uses the same tolerance as the TypeScript editor, so a vertex
// resting on another edge counts as touching on both sides.
func segmentsTouch(a, b, c, d Point) bool {
	const eps = 1e-9
	d1, d2 := cross(a, b, c), cross(a, b, d)
	d3, d4 := cross(c, d, a), cross(c, d, b)
	if oppositeSides(d1, d2, eps) && oppositeSides(d3, d4, eps) {
		return true
	}
	return (math.Abs(d1) <= eps && onSegment(c, a, b)) ||
		(math.Abs(d2) <= eps && onSegment(d, a, b)) ||
		(math.Abs(d3) <= eps && onSegment(a, c, d)) ||
		(math.Abs(d4) <= eps && onSegment(b, c, d))
}

func oppositeSides(a, b, epsilon float64) bool {
	return (a > epsilon && b < -epsilon) || (a < -epsilon && b > epsilon)
}
