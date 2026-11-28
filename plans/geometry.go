package plans

import (
	"fmt"
	"math"
	"sort"
)

// DefaultSplineSegmentsPerPoint is the number of interpolated polygon edges
// produced per control point when flattening a closed body outline spline.
// It matches GuitarHub's SEGMENTS_PER_POINT = 6.
const DefaultSplineSegmentsPerPoint = 6

// Point is a 2D point in millimetres on the guitar's plan-view plane.
// +X runs along the centerline toward the nut/headstock, -X toward the bridge,
// -Y is the bass side, and +Y is the treble side.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Bounds is an axis-aligned 2D bounding box in millimetres.
type Bounds struct {
	MinX float64 `json:"minX"`
	MinY float64 `json:"minY"`
	MaxX float64 `json:"maxX"`
	MaxY float64 `json:"maxY"`
}

// Valid reports whether the bounds have finite coordinates with Min <= Max.
func (b Bounds) Valid() bool {
	if math.IsNaN(b.MinX) || math.IsNaN(b.MinY) || math.IsNaN(b.MaxX) || math.IsNaN(b.MaxY) {
		return false
	}
	if math.IsInf(b.MinX, 0) || math.IsInf(b.MinY, 0) || math.IsInf(b.MaxX, 0) || math.IsInf(b.MaxY, 0) {
		return false
	}
	return b.MinX <= b.MaxX && b.MinY <= b.MaxY
}

// Width returns the X span in millimetres.
func (b Bounds) Width() float64 {
	if !b.Valid() {
		return 0
	}
	return b.MaxX - b.MinX
}

// Height returns the Y span in millimetres.
func (b Bounds) Height() float64 {
	if !b.Valid() {
		return 0
	}
	return b.MaxY - b.MinY
}

// Center returns the midpoint of the bounding box.
func (b Bounds) Center() Point {
	return Point{
		X: (b.MinX + b.MaxX) / 2,
		Y: (b.MinY + b.MaxY) / 2,
	}
}

// Expand grows the bounding box to include p. If b is not yet valid, it is
// initialized to p.
func (b *Bounds) Expand(p Point) {
	if !b.Valid() {
		b.MinX, b.MaxX = p.X, p.X
		b.MinY, b.MaxY = p.Y, p.Y
		return
	}
	if p.X < b.MinX {
		b.MinX = p.X
	}
	if p.X > b.MaxX {
		b.MaxX = p.X
	}
	if p.Y < b.MinY {
		b.MinY = p.Y
	}
	if p.Y > b.MaxY {
		b.MaxY = p.Y
	}
}

// Merge expands b to enclose other if other is valid.
func (b *Bounds) Merge(other Bounds) {
	if !other.Valid() {
		return
	}
	b.Expand(Point{X: other.MinX, Y: other.MinY})
	b.Expand(Point{X: other.MaxX, Y: other.MaxY})
}

func emptyBounds() Bounds {
	return Bounds{
		MinX: math.Inf(1),
		MinY: math.Inf(1),
		MaxX: math.Inf(-1),
		MaxY: math.Inf(-1),
	}
}

func pointsFinite(pts []Point) bool {
	for _, p := range pts {
		if math.IsNaN(p.X) || math.IsInf(p.X, 0) || math.IsNaN(p.Y) || math.IsInf(p.Y, 0) {
			return false
		}
	}
	return true
}

// FlattenOutline samples a closed centripetal Catmull-Rom spline through
// controlPoints, matching Three.js CatmullRomCurve3(controls, true, "centripetal")
// with count = len(controlPoints) * segmentsPerPoint.
// If segmentsPerPoint <= 0, DefaultSplineSegmentsPerPoint (6) is used.
// If segmentsPerPoint == 1, a copy of controlPoints is returned.
func FlattenOutline(controlPoints []Point, segmentsPerPoint int) ([]Point, error) {
	n := len(controlPoints)
	if n < 3 {
		return nil, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("body-outline has %d points, below the 3-point minimum limit; add control points.", n),
			Err:  ErrInvalidSpec,
		}
	}
	if !pointsFinite(controlPoints) {
		return nil, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  "body-outline contains non-finite coordinates outside finite limits; provide finite mm coordinates.",
			Err:  ErrInvalidSpec,
		}
	}
	if segmentsPerPoint <= 0 {
		segmentsPerPoint = DefaultSplineSegmentsPerPoint
	}
	if segmentsPerPoint == 1 {
		out := make([]Point, n)
		copy(out, controlPoints)
		return out, nil
	}

	count := n * segmentsPerPoint
	out := make([]Point, count)
	for d := 0; d < count; d++ {
		t := float64(d) / float64(count)
		p := float64(n) * t
		intPoint := int(math.Floor(p))
		weight := p - float64(intPoint)
		if weight == 0 && intPoint == n {
			intPoint = n - 1
			weight = 1
		}
		idx := ((intPoint % n) + n) % n
		p0 := controlPoints[(idx-1+n)%n]
		p1 := controlPoints[idx]
		p2 := controlPoints[(idx+1)%n]
		p3 := controlPoints[(idx+2)%n]

		dt0 := math.Pow(distSq(p0, p1), 0.25)
		dt1 := math.Pow(distSq(p1, p2), 0.25)
		dt2 := math.Pow(distSq(p2, p3), 0.25)
		if dt1 < 1e-4 {
			dt1 = 1
		}
		if dt0 < 1e-4 {
			dt0 = dt1
		}
		if dt2 < 1e-4 {
			dt2 = dt1
		}

		out[d] = Point{
			X: evalNonuniformCatmullRom(p0.X, p1.X, p2.X, p3.X, dt0, dt1, dt2, weight),
			Y: evalNonuniformCatmullRom(p0.Y, p1.Y, p2.Y, p3.Y, dt0, dt1, dt2, weight),
		}
	}
	return out, nil
}

func distSq(a, b Point) float64 {
	dx := b.X - a.X
	dy := b.Y - a.Y
	return dx*dx + dy*dy
}

func evalNonuniformCatmullRom(x0, x1, x2, x3, dt0, dt1, dt2, t float64) float64 {
	t1 := ((x1-x0)/dt0 - (x2-x0)/(dt0+dt1) + (x2-x1)/dt1) * dt1
	t2 := ((x2-x1)/dt1 - (x3-x1)/(dt1+dt2) + (x3-x2)/dt2) * dt1
	c0 := x1
	c1 := t1
	c2 := -3*x1 + 3*x2 - 2*t1 - t2
	c3 := 2*x1 - 2*x2 + t1 + t2
	tSq := t * t
	return c0 + c1*t + c2*tSq + c3*tSq*t
}

// SignedArea returns the signed area of a closed polygon in mm^2 using the
// shoelace formula. Positive values indicate counter-clockwise winding.
func SignedArea(poly []Point) float64 {
	n := len(poly)
	if n < 3 {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		a := poly[i]
		b := poly[(i+1)%n]
		sum += a.X*b.Y - b.X*a.Y
	}
	return sum / 2
}

// PolygonArea returns the unsigned area of a closed polygon in mm^2.
func PolygonArea(poly []Point) float64 {
	return math.Abs(SignedArea(poly))
}

// PolygonBounds returns the axis-aligned bounding box of poly.
func PolygonBounds(poly []Point) Bounds {
	b := emptyBounds()
	for _, p := range poly {
		b.Expand(p)
	}
	return b
}

// PointInPolygon reports whether p lies inside the closed polygon poly using
// the even-odd ray-casting rule, matching GuitarHub's insidePolygon.
func PointInPolygon(p Point, poly []Point) bool {
	in := false
	n := len(poly)
	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a.Y > p.Y) != (b.Y > p.Y) &&
			p.X < ((b.X-a.X)*(p.Y-a.Y))/(b.Y-a.Y)+a.X {
			in = !in
		}
	}
	return in
}

// SelfIntersects reports whether any two non-adjacent edges of the closed
// polygon cross or touch, using the same predicates and tolerance as
// GuitarHub's document/keepout.go.
func SelfIntersects(poly []Point) bool {
	n := len(poly)
	if n < 4 {
		return false
	}
	for i := 0; i < n; i++ {
		a, b := poly[i], poly[(i+1)%n]
		for j := i + 1; j < n; j++ {
			if j == i+1 || (i == 0 && j == n-1) {
				continue
			}
			if segmentsTouch(a, b, poly[j], poly[(j+1)%n]) {
				return true
			}
		}
	}
	return false
}

func ccw2D(a, b, c Point) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

func onSegment2D(p, a, b Point) bool {
	const eps = 1e-9
	return p.X >= math.Min(a.X, b.X)-eps && p.X <= math.Max(a.X, b.X)+eps &&
		p.Y >= math.Min(a.Y, b.Y)-eps && p.Y <= math.Max(a.Y, b.Y)+eps
}

func segmentsTouch(a, b, c, d Point) bool {
	const eps = 1e-9
	d1, d2 := ccw2D(a, b, c), ccw2D(a, b, d)
	d3, d4 := ccw2D(c, d, a), ccw2D(c, d, b)
	if ((d1 > eps && d2 < -eps) || (d1 < -eps && d2 > eps)) &&
		((d3 > eps && d4 < -eps) || (d3 < -eps && d4 > eps)) {
		return true
	}
	if math.Abs(d1) <= eps && onSegment2D(c, a, b) {
		return true
	}
	if math.Abs(d2) <= eps && onSegment2D(d, a, b) {
		return true
	}
	if math.Abs(d3) <= eps && onSegment2D(a, c, d) {
		return true
	}
	return math.Abs(d4) <= eps && onSegment2D(b, c, d)
}

// SegmentDistance returns the Euclidean distance from point p to segment a-b.
func SegmentDistance(p, a, b Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	len2 := dx*dx + dy*dy
	t := 0.0
	if len2 > 0 {
		t = math.Max(0, math.Min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/len2))
	}
	return math.Hypot(a.X+dx*t-p.X, a.Y+dy*t-p.Y)
}

// SegmentCrossesRectInterior reports whether segment a-b passes through the
// interior of axis-aligned rectangle [minX, minY, maxX, maxY], using
// Liang-Barsky clipping on the slightly inset rectangle so grazing touches do
// not count as crossing.
func SegmentCrossesRectInterior(a, b Point, minX, minY, maxX, maxY float64) bool {
	const eps = 1e-5 // 1e-6 cm in mm
	x0, y0, x1, y1 := minX+eps, minY+eps, maxX-eps, maxY-eps
	if x0 >= x1 || y0 >= y1 {
		return false
	}
	dx, dy := b.X-a.X, b.Y-a.Y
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
			if t > t0 {
				t0 = t
			}
		} else {
			if t < t0 {
				return false
			}
			if t < t1 {
				t1 = t
			}
		}
		return true
	}
	return clip(-dx, a.X-x0) && clip(dx, x1-a.X) && clip(-dy, a.Y-y0) && clip(dy, y1-a.Y) && t1-t0 > 1e-9
}

// OffsetPolygon offsets a closed simple polygon by deltaMM (positive expands
// outward for routing bit clearance; negative shrinks inward).
// Acute corners exceeding a miter limit of 4.0 are beveled cleanly.
func OffsetPolygon(poly []Point, deltaMM float64) ([]Point, error) {
	if math.IsNaN(deltaMM) || math.IsInf(deltaMM, 0) {
		return nil, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("body-outline-offset delta %v mm is outside finite bounds; provide a finite offset in mm.", deltaMM),
			Err:  ErrInvalidSpec,
		}
	}
	if !pointsFinite(poly) {
		return nil, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  "body-outline-offset polygon contains non-finite coordinates outside finite limits; provide finite mm coordinates.",
			Err:  ErrInvalidSpec,
		}
	}
	if deltaMM == 0 {
		out := make([]Point, len(poly))
		copy(out, poly)
		return out, nil
	}

	cleaned := dedupeClosedPolygon(poly)
	n := len(cleaned)
	if n < 3 {
		return nil, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("body-outline-offset polygon has %d distinct vertices, below the 3-vertex minimum limit; supply a valid closed polygon.", n),
			Err:  ErrInvalidSpec,
		}
	}
	signed := SignedArea(cleaned)
	if math.Abs(signed) < 1e-6 {
		return nil, &ValidationError{
			Code: CodeInvalidSpec,
			Msg:  fmt.Sprintf("body-outline-offset polygon area %.6f mm^2 is below the 0.000001 mm^2 minimum limit; provide a non-degenerate polygon.", math.Abs(signed)),
			Err:  ErrInvalidSpec,
		}
	}

	// For CCW winding (signed > 0), outward unit normal of edge (dx, dy) is (dy, -dx)/L.
	// For CW winding (signed < 0), outward unit normal is (-dy, dx)/L.
	orient := 1.0
	if signed < 0 {
		orient = -1.0
	}

	normals := make([]Point, n)
	for i := 0; i < n; i++ {
		a := cleaned[i]
		b := cleaned[(i+1)%n]
		dx, dy := b.X-a.X, b.Y-a.Y
		l := math.Hypot(dx, dy)
		normals[i] = Point{
			X: orient * dy / l,
			Y: -orient * dx / l,
		}
	}

	const minDenom = 0.125 // corresponds to miter limit ~4.0
	out := make([]Point, 0, n)
	for i := 0; i < n; i++ {
		nPrev := normals[(i-1+n)%n]
		nCurr := normals[i]
		v := cleaned[i]

		dot := nPrev.X*nCurr.X + nPrev.Y*nCurr.Y
		denom := 1.0 + dot
		if denom >= minDenom {
			scale := deltaMM / denom
			out = append(out, Point{
				X: v.X + scale*(nPrev.X+nCurr.X),
				Y: v.Y + scale*(nPrev.Y+nCurr.Y),
			})
			continue
		}

		// Bevel fallback for sharp corners so miter spikes do not explode.
		out = append(out,
			Point{X: v.X + deltaMM*nPrev.X, Y: v.Y + deltaMM*nPrev.Y},
			Point{X: v.X + deltaMM*nCurr.X, Y: v.Y + deltaMM*nCurr.Y},
		)
	}
	return out, nil
}

func dedupeClosedPolygon(poly []Point) []Point {
	const eps = 1e-9
	out := make([]Point, 0, len(poly))
	for _, p := range poly {
		if len(out) == 0 || math.Hypot(p.X-out[len(out)-1].X, p.Y-out[len(out)-1].Y) > eps {
			out = append(out, p)
		}
	}
	for len(out) > 1 && math.Hypot(out[0].X-out[len(out)-1].X, out[0].Y-out[len(out)-1].Y) <= eps {
		out = out[:len(out)-1]
	}
	return out
}

// RoundedRect builds a closed polygon for a rectangle of size lengthX x widthY
// centered at center, with cornerRadiusMM rounded corners, rotated counter-clockwise
// by angleRad in the XY plane.
func RoundedRect(center Point, lengthX, widthY, cornerRadiusMM, angleRad float64, arcSegments int) []Point {
	hx := lengthX / 2
	hy := widthY / 2
	r := math.Max(0, math.Min(cornerRadiusMM, math.Min(hx, hy)))
	if arcSegments <= 0 {
		arcSegments = 4
	}

	var local []Point
	if r <= 1e-6 {
		local = []Point{
			{X: -hx, Y: -hy},
			{X: hx, Y: -hy},
			{X: hx, Y: hy},
			{X: -hx, Y: hy},
		}
	} else {
		corners := []struct {
			cx, cy float64
			start  float64
		}{
			{hx - r, hy - r, 0},
			{-hx + r, hy - r, math.Pi / 2},
			{-hx + r, -hy + r, math.Pi},
			{hx - r, -hy + r, 3 * math.Pi / 2},
		}
		local = make([]Point, 0, 4*(arcSegments+1))
		for _, c := range corners {
			for s := 0; s <= arcSegments; s++ {
				a := c.start + (math.Pi/2)*float64(s)/float64(arcSegments)
				local = append(local, Point{
					X: c.cx + r*math.Cos(a),
					Y: c.cy + r*math.Sin(a),
				})
			}
		}
	}

	cosA, sinA := math.Cos(angleRad), math.Sin(angleRad)
	out := make([]Point, len(local))
	for i, p := range local {
		out[i] = Point{
			X: center.X + p.X*cosA - p.Y*sinA,
			Y: center.Y + p.X*sinA + p.Y*cosA,
		}
	}
	return out
}

// CirclePolygon builds a closed CCW polygon approximating a circle of radiusMM
// centered at center.
func CirclePolygon(center Point, radiusMM float64, segments int) []Point {
	if segments < 8 {
		segments = 36
	}
	out := make([]Point, segments)
	for i := 0; i < segments; i++ {
		a := 2 * math.Pi * float64(i) / float64(segments)
		out[i] = Point{
			X: center.X + radiusMM*math.Cos(a),
			Y: center.Y + radiusMM*math.Sin(a),
		}
	}
	return out
}

// ControlDisk represents a circular clearance footprint around a pot or switch.
type ControlDisk struct {
	Center   Point
	RadiusMM float64
}

// ConvexHull computes the counter-clockwise convex hull of pts using Andrew's
// monotone chain algorithm.
func ConvexHull(pts []Point) []Point {
	if len(pts) == 0 {
		return nil
	}
	sorted := make([]Point, len(pts))
	copy(sorted, pts)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].X != sorted[j].X {
			return sorted[i].X < sorted[j].X
		}
		return sorted[i].Y < sorted[j].Y
	})

	deduped := make([]Point, 0, len(sorted))
	for _, p := range sorted {
		if len(deduped) == 0 || math.Hypot(p.X-deduped[len(deduped)-1].X, p.Y-deduped[len(deduped)-1].Y) > 1e-9 {
			deduped = append(deduped, p)
		}
	}
	if len(deduped) <= 2 {
		return deduped
	}

	lower := make([]Point, 0, len(deduped))
	for _, p := range deduped {
		for len(lower) >= 2 && ccw2D(lower[len(lower)-2], lower[len(lower)-1], p) <= 1e-12 {
			lower = lower[:len(lower)-1]
		}
		lower = append(lower, p)
	}
	upper := make([]Point, 0, len(deduped))
	for i := len(deduped) - 1; i >= 0; i-- {
		p := deduped[i]
		for len(upper) >= 2 && ccw2D(upper[len(upper)-2], upper[len(upper)-1], p) <= 1e-12 {
			upper = upper[:len(upper)-1]
		}
		upper = append(upper, p)
	}

	hull := make([]Point, 0, len(lower)+len(upper)-2)
	hull = append(hull, lower[:len(lower)-1]...)
	hull = append(hull, upper[:len(upper)-1]...)
	return hull
}

// ConvexHullOfDisks returns a smooth rounded convex polygon enclosing every
// circular control disk in disks. For a single disk it yields a circle; for two
// or more disks in a row or slanted grid it yields a rounded rectangle or
// slanted rounded parallelogram following the layout.
func ConvexHullOfDisks(disks []ControlDisk, arcSegments int) []Point {
	if len(disks) == 0 {
		return nil
	}
	if arcSegments < 8 {
		arcSegments = 36
	}
	pts := make([]Point, 0, len(disks)*arcSegments)
	for _, d := range disks {
		if d.RadiusMM <= 0 {
			pts = append(pts, d.Center)
			continue
		}
		pts = append(pts, CirclePolygon(d.Center, d.RadiusMM, arcSegments)...)
	}
	return ConvexHull(pts)
}

// PolygonClearanceToOutline reports whether closed polygon inner lies wholly
// inside closed polygon outer, together with the minimum boundary-to-boundary
// distance in mm (negative if outside, 0 if touching or crossing).
func PolygonClearanceToOutline(inner, outer []Point) (inside bool, clearanceMM float64) {
	if len(inner) < 3 || len(outer) < 3 {
		return false, -1
	}

	minDist := math.Inf(1)
	allIn := true
	for _, vi := range inner {
		if !PointInPolygon(vi, outer) {
			allIn = false
		}
		for j := 0; j < len(outer); j++ {
			d := SegmentDistance(vi, outer[j], outer[(j+1)%len(outer)])
			if d < minDist {
				minDist = d
			}
		}
	}
	if !allIn {
		return false, -minDist
	}

	for i := 0; i < len(inner); i++ {
		a, b := inner[i], inner[(i+1)%len(inner)]
		for j := 0; j < len(outer); j++ {
			if segmentsTouch(a, b, outer[j], outer[(j+1)%len(outer)]) {
				return false, 0
			}
		}
	}

	for _, vo := range outer {
		for i := 0; i < len(inner); i++ {
			d := SegmentDistance(vo, inner[i], inner[(i+1)%len(inner)])
			if d < minDist {
				minDist = d
			}
		}
	}
	return true, minDist
}

// CircleClearanceToOutline reports whether a circle (center, radiusMM) lies
// wholly inside closed polygon outer, together with the remaining clearance in
// mm from the circle perimeter to the nearest outline edge.
func CircleClearanceToOutline(center Point, radiusMM float64, outer []Point) (inside bool, clearanceMM float64) {
	if len(outer) < 3 {
		return false, -radiusMM
	}
	minDist := math.Inf(1)
	for i := 0; i < len(outer); i++ {
		d := SegmentDistance(center, outer[i], outer[(i+1)%len(outer)])
		if d < minDist {
			minDist = d
		}
	}
	if !PointInPolygon(center, outer) {
		return false, -minDist - radiusMM
	}
	return minDist >= radiusMM, minDist - radiusMM
}

// ClosestOutlinePointAndInwardNormal finds the nearest point on the closed
// polygon outline to p, plus the unit inward normal (pointing into the body)
// and unit edge tangent at that location.
func ClosestOutlinePointAndInwardNormal(p Point, outline []Point) (edgePt, inwardNormal, tangent Point) {
	n := len(outline)
	if n < 2 {
		return p, Point{X: 1, Y: 0}, Point{X: 0, Y: 1}
	}

	bestDist := math.Inf(1)
	bestIdx := 0
	bestProj := outline[0]
	for i := 0; i < n; i++ {
		a, b := outline[i], outline[(i+1)%n]
		dx, dy := b.X-a.X, b.Y-a.Y
		len2 := dx*dx + dy*dy
		t := 0.0
		if len2 > 0 {
			t = math.Max(0, math.Min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/len2))
		}
		proj := Point{X: a.X + dx*t, Y: a.Y + dy*t}
		d := math.Hypot(p.X-proj.X, p.Y-proj.Y)
		if d < bestDist {
			bestDist = d
			bestIdx = i
			bestProj = proj
		}
	}

	a, b := outline[bestIdx], outline[(bestIdx+1)%n]
	dx, dy := b.X-a.X, b.Y-a.Y
	l := math.Hypot(dx, dy)
	if l == 0 {
		return bestProj, Point{X: 1, Y: 0}, Point{X: 0, Y: 1}
	}
	tang := Point{X: dx / l, Y: dy / l}

	orient := 1.0
	if SignedArea(outline) < 0 {
		orient = -1.0
	}
	inward := Point{X: -orient * tang.Y, Y: orient * tang.X}
	mid := Point{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
	if !PointInPolygon(Point{X: mid.X + 0.05*inward.X, Y: mid.Y + 0.05*inward.Y}, outline) {
		inward = Point{X: -inward.X, Y: -inward.Y}
	}
	return bestProj, inward, tang
}

// PolygonDistance returns the minimum boundary-to-boundary Euclidean distance in
// mm between closed polygons a and b, or 0 if they overlap or touch.
func PolygonDistance(a, b []Point) float64 {
	if len(a) < 3 || len(b) < 3 {
		return 0
	}
	for _, p := range a {
		if PointInPolygon(p, b) {
			return 0
		}
	}
	for _, p := range b {
		if PointInPolygon(p, a) {
			return 0
		}
	}
	for i := 0; i < len(a); i++ {
		a0, a1 := a[i], a[(i+1)%len(a)]
		for j := 0; j < len(b); j++ {
			if segmentsTouch(a0, a1, b[j], b[(j+1)%len(b)]) {
				return 0
			}
		}
	}
	minDist := math.Inf(1)
	for _, p := range a {
		for j := 0; j < len(b); j++ {
			if d := SegmentDistance(p, b[j], b[(j+1)%len(b)]); d < minDist {
				minDist = d
			}
		}
	}
	for _, p := range b {
		for i := 0; i < len(a); i++ {
			if d := SegmentDistance(p, a[i], a[(i+1)%len(a)]); d < minDist {
				minDist = d
			}
		}
	}
	return minDist
}

// RotatePolygon returns a copy of pts rotated counter-clockwise around pivot by angleRad.
func RotatePolygon(pts []Point, pivot Point, angleRad float64) []Point {
	cosA, sinA := math.Cos(angleRad), math.Sin(angleRad)
	out := make([]Point, len(pts))
	for i, p := range pts {
		dx, dy := p.X-pivot.X, p.Y-pivot.Y
		out[i] = Point{
			X: pivot.X + dx*cosA - dy*sinA,
			Y: pivot.Y + dx*sinA + dy*cosA,
		}
	}
	return out
}

// TranslatePolygon returns a copy of pts shifted by (dx, dy).
func TranslatePolygon(pts []Point, dx, dy float64) []Point {
	out := make([]Point, len(pts))
	for i, p := range pts {
		out[i] = Point{X: p.X + dx, Y: p.Y + dy}
	}
	return out
}

// MirrorPointY mirrors p across the guitar centerline Y = 0 (back view).
func MirrorPointY(p Point) Point {
	return Point{X: p.X, Y: -p.Y}
}

// MirrorPolygonY mirrors a polygon across Y = 0 (back view).
func MirrorPolygonY(pts []Point) []Point {
	out := make([]Point, len(pts))
	for i, p := range pts {
		out[i] = MirrorPointY(p)
	}
	return out
}
