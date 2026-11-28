package outline

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"slices"
	"testing"
)

type vectorFile struct {
	Cases []struct {
		Name   string       `json:"name"`
		Body   string       `json:"body"`
		Points [][2]float64 `json:"points"`
		Legal  bool         `json:"legal"`
		Zones  []string     `json:"zones"`
	} `json:"cases"`
}

func toPoints(raw [][2]float64) []Point {
	ps := make([]Point, len(raw))
	for i, p := range raw {
		ps[i] = Point(p)
	}
	return ps
}

func uncovered(points []Point, body string) []string {
	var ids []string
	for _, z := range Zones(body) {
		if !Covers(points, z.Shape) {
			ids = append(ids, z.ID)
		}
	}
	return ids
}

// The shared vectors are the contract with the TypeScript package: the same
// verdict and the same cut zones for every case.
func TestSharedVectors(t *testing.T) {
	raw, err := os.ReadFile("../spec/keepout-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var f vectorFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) == 0 {
		t.Fatal("no vectors")
	}
	for _, c := range f.Cases {
		t.Run(c.Name, func(t *testing.T) {
			points := toPoints(c.Points)
			err := Check(points, c.Body)
			if legal := err == nil; legal != c.Legal {
				t.Fatalf("legal %v, want %v (err %v)", legal, c.Legal, err)
			}
			cut := uncovered(points, c.Body)
			for _, want := range c.Zones {
				if !slices.Contains(cut, want) {
					t.Errorf("zone %s not cut, cut %v", want, cut)
				}
			}
		})
	}
}

func TestEveryBodyHasItsHardware(t *testing.T) {
	for _, body := range []string{"st", "te", "lp", "ex", "v"} {
		var ids []string
		for _, z := range Zones(body) {
			ids = append(ids, z.ID)
		}
		for _, want := range []string{"pickup-1", "pickup-2", "pickup-3", "bridge", "switch", "neck-pocket"} {
			if !slices.Contains(ids, want) {
				t.Errorf("%s: no %s zone in %v", body, want, ids)
			}
		}
	}
	if Zones("custom") != nil {
		t.Error("a body without a layout must have no zones")
	}
}

func TestCheckCodes(t *testing.T) {
	square := []Point{{-60, -20}, {-2, -20}, {-2, 20}, {-60, 20}}
	tests := []struct {
		name   string
		points []Point
		code   string
	}{
		{"two points", square[:2], CodeTooFewPoints},
		{"NaN coordinate", []Point{{-60, -20}, {math.NaN(), -20}, {-2, 20}}, CodeNotFinite},
		{"bow tie", []Point{{-60, -20}, {-2, 20}, {-2, -20}, {-60, 20}}, CodeSelfIntersects},
		{"dent across a knob", []Point{{-60, -20}, {-2, -20}, {-2, 20}, {-33, 9}, {-60, 20}}, CodeEntersHardware},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var oe *Error
			if err := Check(tc.points, "st"); !errors.As(err, &oe) || oe.Code != tc.code {
				t.Fatalf("err %v, want code %s", err, tc.code)
			}
		})
	}
	if err := Check(square, "st"); err != nil {
		t.Fatalf("square refused: %v", err)
	}
}

// An edge lying on a zone's side does not cut it: the neck wall rests on the
// pocket's edge in every factory body.
func TestEdgeOnRectangleSideIsAllowed(t *testing.T) {
	s := Shape{Rect: [4]float64{-10, -2, 0, 2}}
	poly := []Point{{-20, -5}, {0, -5}, {0, 5}, {-20, 5}}
	if !Covers(poly, s) {
		t.Fatal("rectangle with a side on the outline was not covered")
	}
}
