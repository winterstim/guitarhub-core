package plans_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	plans "github.com/winterstim/guitarhub-core/plans"
	"github.com/winterstim/guitarhub-core/plans/render"
)

var updateGolden = flag.Bool("update", false, "update golden SVG/DXF files")

func TestGolden(t *testing.T) {
	specs := []string{
		"classic-s-hss",
		"modern-7-multiscale",
		"custom-offset",
		"single-cut-lp",
	}

	for _, name := range specs {
		name := name
		t.Run(name, func(t *testing.T) {
			specPath := filepath.Join("testdata", name+".json")
			raw, err := os.ReadFile(specPath)
			if err != nil {
				t.Fatalf("read %s: %v", specPath, err)
			}

			spec := decodeStrictSpec(t, raw, specPath)

			plan, err := plans.Generate(spec, plans.Options{})
			if err != nil {
				t.Fatalf("plans.Generate(%s): %v", name, err)
			}

			verifyCentersInsideBody(t, plan)

			svg1 := renderToBytes(t, "SVG", func(w io.Writer) error { return render.WriteSVG(w, plan) })
			svg2 := renderToBytes(t, "SVG", func(w io.Writer) error { return render.WriteSVG(w, plan) })
			if !bytes.Equal(svg1, svg2) {
				t.Fatalf("SVG render is not deterministic:\n%s", byteDiffSummary(svg1, svg2))
			}

			dxf1 := renderToBytes(t, "DXF", func(w io.Writer) error { return render.WriteDXF(w, plan) })
			dxf2 := renderToBytes(t, "DXF", func(w io.Writer) error { return render.WriteDXF(w, plan) })
			if !bytes.Equal(dxf1, dxf2) {
				t.Fatalf("DXF render is not deterministic:\n%s", byteDiffSummary(dxf1, dxf2))
			}

			pdf1 := renderToBytes(t, "PDF", func(w io.Writer) error { return render.WritePDF(w, plan) })
			pdf2 := renderToBytes(t, "PDF", func(w io.Writer) error { return render.WritePDF(w, plan) })
			if len(pdf1) == 0 {
				t.Fatal("PDF render produced empty output")
			}
			if !bytes.Equal(pdf1, pdf2) {
				t.Fatalf("PDF render is not deterministic:\n%s", byteDiffSummary(pdf1, pdf2))
			}

			bom1 := renderToBytes(t, "BOM", func(w io.Writer) error { return render.WriteBOM(w, plan) })
			bom2 := renderToBytes(t, "BOM", func(w io.Writer) error { return render.WriteBOM(w, plan) })
			if len(bom1) == 0 {
				t.Fatal("BOM render produced empty output")
			}
			if !bytes.Equal(bom1, bom2) {
				t.Fatalf("BOM render is not deterministic:\n%s", byteDiffSummary(bom1, bom2))
			}

			if name == "single-cut-lp" {
				swCav, ok := plan.Layer(plans.LayerSwitchCavity)
				if !ok || len(swCav.Routes) == 0 {
					t.Fatalf("single-cut-lp expected separated SWITCH_CAVITY route")
				}
				if !bytes.Contains(bom1, []byte("wire channel: drill or route, maker's choice")) {
					t.Errorf("single-cut-lp BOM missing wire channel maker's choice note")
				}
			}

			checkOrUpdateGolden(t, filepath.Join("testdata", "golden", name+".svg"), svg1)
			checkOrUpdateGolden(t, filepath.Join("testdata", "golden", name+".dxf"), dxf1)
		})
	}
}

func decodeStrictSpec(t *testing.T, raw []byte, path string) plans.Spec {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	var spec plans.Spec
	if err := dec.Decode(&spec); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		t.Fatalf("decode %s: unexpected trailing JSON token (err=%v)", path, err)
	}
	return spec
}

func verifyCentersInsideBody(t *testing.T, plan plans.Plan) {
	t.Helper()
	outline := plan.BodyOutline

	if !plans.PointInPolygon(plan.Spec.Neck.Pocket.Center, outline) {
		t.Errorf("neck pocket center %+v is outside BodyOutline", plan.Spec.Neck.Pocket.Center)
	}
	for _, pu := range plan.Spec.Pickups {
		if !plans.PointInPolygon(pu.Center, outline) {
			t.Errorf("pickup %q (%s) center %+v is outside BodyOutline", pu.Slot, pu.Type, pu.Center)
		}
	}
	for _, k := range plan.Spec.Knobs {
		if !plans.PointInPolygon(k.Center, outline) {
			t.Errorf("knob %q center %+v is outside BodyOutline", k.Name, k.Center)
		}
	}
	if plan.Spec.Switch != nil {
		if !plans.PointInPolygon(plan.Spec.Switch.Center, outline) {
			t.Errorf("switch (%s) center %+v is outside BodyOutline", plan.Spec.Switch.Type, plan.Spec.Switch.Center)
		}
	}
}

func renderToBytes(t *testing.T, label string, fn func(io.Writer) error) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := fn(&buf); err != nil {
		t.Fatalf("render %s: %v", label, err)
	}
	return buf.Bytes()
}

func checkOrUpdateGolden(t *testing.T, goldenPath string, got []byte) {
	t.Helper()
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(goldenPath), err)
		}
		if err := os.WriteFile(goldenPath, got, 0o644); err != nil {
			t.Fatalf("write golden %s: %v", goldenPath, err)
		}
		return
	}

	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden %s: %v (run with -update to generate)", goldenPath, err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("golden mismatch for %s:\n%s", goldenPath, byteDiffSummary(want, got))
	}
}

func byteDiffSummary(want, got []byte) string {
	minLen := len(want)
	if len(got) < minLen {
		minLen = len(got)
	}

	diffOffset := minLen
	line := 1
	col := 1
	for i := 0; i < minLen; i++ {
		if want[i] != got[i] {
			diffOffset = i
			break
		}
		if want[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}

	wantLine := extractLine(want, line)
	gotLine := extractLine(got, line)
	return fmt.Sprintf(
		"byte length: want %d, got %d\nfirst difference at byte offset %d (line %d, col %d)\nwant line %d: %q\ngot  line %d: %q",
		len(want), len(got), diffOffset, line, col, line, wantLine, line, gotLine,
	)
}

func extractLine(data []byte, targetLine int) string {
	lines := bytes.Split(data, []byte("\n"))
	idx := targetLine - 1
	if idx < 0 || idx >= len(lines) {
		return "<EOF>"
	}
	s := string(lines[idx])
	if len(s) > 200 {
		return s[:200] + "..."
	}
	return s
}
