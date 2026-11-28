package plans_test

import (
	"errors"
	"math"
	"os"
	"strings"
	"testing"

	plans "github.com/winterstim/guitarhub-core/plans"
)

func TestFromDocumentJSON_SampleDocument(t *testing.T) {
	raw, err := os.ReadFile("testdata/guitarhub-sample-doc.json")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := plans.FromDocumentJSON(raw)
	if err != nil {
		t.Fatalf("FromDocumentJSON failed: %v", err)
	}

	checkSampleDocument(t, spec)

	// Converted spec must generate a full valid production plan.
	plan, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		t.Fatalf("plans.Generate on converted document failed: %v", err)
	}
	if len(plan.Layers) != 16 {
		t.Errorf("got %d layers, want 16", len(plan.Layers))
	}
}

func checkSampleDocument(t *testing.T, spec plans.Spec) {
	t.Helper()
	if spec.Body.Shape != "st" {
		t.Errorf("Body.Shape = %q, want st", spec.Body.Shape)
	}
	if spec.Body.ThicknessMM != 45.0 {
		t.Errorf("ThicknessMM = %v, want 45.0", spec.Body.ThicknessMM)
	}
	if math.Abs(spec.Neck.Scale.LengthMM-649.0) > 1e-9 {
		t.Errorf("Scale.LengthMM = %v, want 649.0", spec.Neck.Scale.LengthMM)
	}
	if spec.Neck.FretCount != 22 {
		t.Errorf("FretCount = %d, want 22", spec.Neck.FretCount)
	}
	if math.Abs(spec.Neck.NutWidthMM-42.8) > 1e-9 {
		t.Errorf("NutWidthMM = %v, want 42.8", spec.Neck.NutWidthMM)
	}
	if len(spec.Pickups) != 3 {
		t.Fatalf("got %d pickups, want 3", len(spec.Pickups))
	}
	if spec.Pickups[0].Type != "humbucker" || spec.Pickups[1].Type != "single" || spec.Pickups[2].Type != "single" {
		t.Errorf("unexpected pickup types: %+v", spec.Pickups)
	}
	if spec.Bridge.Type != "vintage_trem" {
		t.Errorf("Bridge.Type = %q, want vintage_trem", spec.Bridge.Type)
	}
	if spec.Notes != "Rolled fretboard edges, shielded cavities" {
		t.Errorf("Notes = %q", spec.Notes)
	}
}

func TestFromDocumentJSON_AllFactoryShapesGenerateCleanly(t *testing.T) {
	for _, shape := range []string{"st", "te", "lp", "ex", "v"} {
		doc := `{"version":1,"body":{"shape":"` + shape + `"},"hardware":{"bridge":"fixed","pickups":["humbucker","none","humbucker"]}}`
		spec, err := plans.FromDocumentJSON([]byte(doc))
		if err != nil {
			t.Fatalf("%s FromDocumentJSON failed: %v", shape, err)
		}
		plan, err := plans.Generate(spec, plans.Options{})
		if err != nil {
			t.Fatalf("%s Generate failed: %v", shape, err)
		}
		swCav, ok := plan.Layer(plans.LayerSwitchCavity)
		if !ok {
			t.Fatalf("%s missing SWITCH_CAVITY layer", shape)
		}
		if shape == "lp" && len(swCav.Routes) == 0 {
			t.Errorf("lp should produce a separate SWITCH_CAVITY route")
		}
		if shape != "lp" && len(swCav.Routes) != 0 {
			t.Errorf("%s should include switch in CONTROL_CAVITY, got %d SWITCH_CAVITY routes", shape, len(swCav.Routes))
		}
	}
}

func TestFromDocumentJSON_DefaultsAndErrors(t *testing.T) {
	// Minimal document without explicit outline uses built-in factory shape.
	minimal := `{"version":1,"body":{"shape":"lp"},"hardware":{"bridge":"tune-o-matic","pickups":["humbucker","none","humbucker"]}}`
	spec, err := plans.FromDocumentJSON([]byte(minimal))
	if err != nil {
		t.Fatalf("minimal lp doc failed: %v", err)
	}
	if len(spec.Body.Outline) < 50 {
		t.Errorf("expected built-in lp outline, got %d points", len(spec.Body.Outline))
	}
	if len(spec.Pickups) != 2 {
		t.Errorf("expected 2 non-none pickups, got %d", len(spec.Pickups))
	}
	if _, err := plans.Generate(spec, plans.Options{}); err != nil {
		t.Fatalf("Generate on minimal lp doc failed: %v", err)
	}

	// Case-variant / duplicate keys and bad version must fail with ErrInvalidSpec.
	badCases := []string{
		`{"version":2,"body":{"shape":"st"}}`,
		`{"version":1,"body":{"shape":"st"},"BODY":{"shape":"te"}}`,
		`{"version":1,"body":{"shape":"st","unknown":1}}`,
	}
	for _, raw := range badCases {
		if _, err := plans.FromDocumentJSON([]byte(raw)); !errors.Is(err, plans.ErrInvalidSpec) {
			t.Errorf("expected ErrInvalidSpec for %s, got %v", raw, err)
		}
	}

	// Keep-out violation when converting and generating.
	cutRaw, err := os.ReadFile("testdata/guitarhub-sample-doc.json")
	if err != nil {
		t.Fatal(err)
	}
	cutDoc := strings.Replace(string(cutRaw), `[-36.11, 12.59]`, `[-33, 9]`, 1)
	_ = cutDoc
	notch := strings.Replace(string(cutRaw), `[-36.8, 16.1]`, `[-33.23, 9.26]`, 1)
	notchSpec, err := plans.FromDocumentJSON([]byte(notch))
	if err != nil {
		t.Fatalf("FromDocumentJSON failed unexpectedly: %v", err)
	}
	if _, err := plans.Generate(notchSpec, plans.Options{}); !errors.Is(err, plans.ErrOutlineEntersHardware) {
		t.Errorf("expected ErrOutlineEntersHardware, got %v", err)
	}
}
