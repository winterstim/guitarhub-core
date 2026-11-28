package plans

import (
	"math"
	"testing"
)

func TestFlattenOutline(t *testing.T) {
	square := []Point{
		{X: -100, Y: -50},
		{X: 100, Y: -50},
		{X: 100, Y: 50},
		{X: -100, Y: 50},
	}

	pts, err := FlattenOutline(square, 0)
	if err != nil {
		t.Fatalf("FlattenOutline failed: %v", err)
	}
	if len(pts) != len(square)*DefaultSplineSegmentsPerPoint {
		t.Fatalf("got %d points, want %d", len(pts), len(square)*DefaultSplineSegmentsPerPoint)
	}

	// Catmull-Rom interpolates each control point at d % segmentsPerPoint == 0.
	for i, ctrl := range square {
		got := pts[i*DefaultSplineSegmentsPerPoint]
		if math.Hypot(got.X-ctrl.X, got.Y-ctrl.Y) > 1e-9 {
			t.Errorf("control point %d: got (%v, %v), want (%v, %v)", i, got.X, got.Y, ctrl.X, ctrl.Y)
		}
	}

	// Deterministic across calls.
	pts2, err := FlattenOutline(square, 6)
	if err != nil {
		t.Fatal(err)
	}
	for i := range pts {
		if pts[i] != pts2[i] {
			t.Fatalf("non-deterministic output at index %d: %v vs %v", i, pts[i], pts2[i])
		}
	}

	// Reject < 3 points and NaN.
	if _, err := FlattenOutline(square[:2], 6); err == nil {
		t.Error("expected error for < 3 control points")
	}
	if _, err := FlattenOutline([]Point{{0, 0}, {1, 0}, {math.NaN(), 1}}, 6); err == nil {
		t.Error("expected error for NaN coordinate")
	}
}

func TestPolygonAreaBoundsAndPointInPolygon(t *testing.T) {
	// L-shaped concave polygon.
	poly := []Point{
		{0, 0},
		{100, 0},
		{100, 40},
		{40, 40},
		{40, 100},
		{0, 100},
	}
	area := PolygonArea(poly)
	wantArea := 100.0*40.0 + 40.0*60.0 // 6400 mm^2
	if math.Abs(area-wantArea) > 1e-9 {
		t.Errorf("PolygonArea = %v, want %v", area, wantArea)
	}
	b := PolygonBounds(poly)
	if b.MinX != 0 || b.MinY != 0 || b.MaxX != 100 || b.MaxY != 100 {
		t.Errorf("PolygonBounds = %+v, want [0,0..100,100]", b)
	}
	if !PointInPolygon(Point{20, 80}, poly) {
		t.Error("expected (20,80) inside L-shape")
	}
	if PointInPolygon(Point{60, 60}, poly) {
		t.Error("expected (60,60) outside concave notch of L-shape")
	}
}

func TestSelfIntersects(t *testing.T) {
	clean := []Point{{0, 0}, {100, 0}, {100, 50}, {0, 50}}
	if SelfIntersects(clean) {
		t.Error("clean rectangle flagged as self-intersecting")
	}

	bowtie := []Point{{0, 0}, {100, 50}, {100, 0}, {0, 50}}
	if !SelfIntersects(bowtie) {
		t.Error("bowtie polygon not detected as self-intersecting")
	}

	// Pinch where a non-adjacent vertex touches another edge.
	touching := []Point{{0, 0}, {100, 0}, {100, 100}, {50, 0}, {0, 100}}
	if !SelfIntersects(touching) {
		t.Error("edge-touching polygon not detected as self-intersecting")
	}
}

func TestOffsetPolygon(t *testing.T) {
	rect := []Point{{0, 0}, {100, 0}, {100, 50}, {0, 50}}

	expanded, err := OffsetPolygon(rect, 3.0)
	if err != nil {
		t.Fatalf("outward offset failed: %v", err)
	}
	wantExpArea := 106.0 * 56.0
	if got := PolygonArea(expanded); math.Abs(got-wantExpArea) > 1e-6 {
		t.Errorf("expanded area = %v, want %v", got, wantExpArea)
	}

	shrunk, err := OffsetPolygon(rect, -2.0)
	if err != nil {
		t.Fatalf("inward offset failed: %v", err)
	}
	wantShrunkArea := 96.0 * 46.0
	if got := PolygonArea(shrunk); math.Abs(got-wantShrunkArea) > 1e-6 {
		t.Errorf("shrunk area = %v, want %v", got, wantShrunkArea)
	}

	// Sharp acute triangle triggers miter bevel fallback cleanly.
	spike := []Point{{0, 0}, {100, 1}, {0, 2}}
	beveled, err := OffsetPolygon(spike, 5.0)
	if err != nil {
		t.Fatalf("acute offset failed: %v", err)
	}
	if len(beveled) <= 3 {
		t.Errorf("expected beveled vertex count > 3, got %d", len(beveled))
	}
	b := PolygonBounds(beveled)
	if b.MaxX > 110 {
		t.Errorf("miter spike not beveled: MaxX = %v", b.MaxX)
	}
}

func TestPolygonAndCircleClearanceAndConvexHullOfDisks(t *testing.T) {
	outer := []Point{{0, 0}, {100, 0}, {100, 80}, {0, 80}}
	inner := []Point{{10, 10}, {90, 10}, {90, 70}, {10, 70}}
	inside, clearance := PolygonClearanceToOutline(inner, outer)
	if !inside || math.Abs(clearance-10.0) > 1e-9 {
		t.Errorf("PolygonClearanceToOutline = (%v, %v), want (true, 10)", inside, clearance)
	}

	crossing := []Point{{10, 10}, {105, 10}, {105, 70}, {10, 70}}
	inside2, _ := PolygonClearanceToOutline(crossing, outer)
	if inside2 {
		t.Error("crossing polygon reported as inside")
	}

	cIn, cClear := CircleClearanceToOutline(Point{50, 40}, 10.0, outer)
	if !cIn || math.Abs(cClear-30.0) > 1e-9 {
		t.Errorf("CircleClearanceToOutline = (%v, %v), want (true, 30)", cIn, cClear)
	}

	hull := ConvexHullOfDisks([]ControlDisk{
		{Center: Point{0, 0}, RadiusMM: 14.75},
		{Center: Point{40, 20}, RadiusMM: 14.75},
	}, 36)
	if SelfIntersects(hull) {
		t.Fatal("ConvexHullOfDisks self-intersects")
	}
	if !PointInPolygon(Point{20, 10}, hull) {
		t.Error("midpoint between disks should lie inside convex hull")
	}
}
