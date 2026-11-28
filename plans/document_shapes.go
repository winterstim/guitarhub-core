package plans

import (
	"math"
)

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
			Shape: "st", ThicknessMM: 45.0, EdgeRadiusMM: 6.0, OutlineMode: outlineSpline,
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
			Shape: "te", ThicknessMM: 44.5, EdgeRadiusMM: 4.0, OutlineMode: outlineSpline,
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
			Shape: "lp", ThicknessMM: 50.0, EdgeRadiusMM: 5.0, OutlineMode: outlineSpline,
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
			Shape: "ex", ThicknessMM: 44.0, EdgeRadiusMM: 3.0, OutlineMode: outlineSpline,
			Outline: roundedCornersCM([]cornerSpec{
				{-12.05, 3.2, 0},
				{-12.95, 4.4, 0.8},
				{-11.65, 6.6, 1.6},
				{-2.65, 18.0, 1.0},
				{-27.35, 10.6, 1.0},
				{-40.75, 16.4, 0.8},
				{-44.65, 10.9, 6},
				{-48.35, 3.0, 6},
				{-51.55, -5.8, 6},
				{-53.55, -14.0, 4},
				{-54.25, -19.8, 0.9},
				{-26.35, -6.6, 1.2},
				{-14.95, -8.4, 1.0},
				{-12.05, -3.2, 0},
			}, 1.5),
		}, true
	case "v":
		return BodySpec{
			Shape: "v", ThicknessMM: 44.0, EdgeRadiusMM: 3.0, OutlineMode: outlineSpline,
			Outline: roundedCornersCM([]cornerSpec{
				{-12.3, 2.9, 0},
				{-13.4, 4.2, 1.5},
				{-14.4, 6.1, 0.6},
				{-58.1, 21.9, 1.4},
				{-60.6, 19.4, 1.4},
				{-41.4, 0, 2.2},
				{-60.6, -19.4, 1.4},
				{-58.1, -21.9, 1.4},
				{-14.4, -6.1, 0.6},
				{-13.4, -4.2, 1.5},
				{-12.3, -2.9, 0},
			}, 1.5),
		}, true
	default:
		return BodySpec{}, false
	}
}
