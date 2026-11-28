package render_test

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	plans "github.com/winterstim/guitarhub-core/plans"
	"github.com/winterstim/guitarhub-core/plans/render"
)

func standardTestPlan(t *testing.T) plans.Plan {
	t.Helper()
	spec, err := plans.FromDocumentJSON([]byte(`{
		"version": 1,
		"body": {"shape": "st", "wood": "Alder"},
		"neck": {
			"wood": "Roasted Maple",
			"scale": 64.77,
			"nutWidth": 4.28,
			"endWidth": 5.65,
			"fretboard": {"frets": 22, "radius": 24.13}
		},
		"hardware": {"bridge": "tremolo", "pickups": ["humbucker", "single", "single"]}
	}`))
	if err != nil {
		t.Fatalf("FromDocumentJSON failed: %v", err)
	}
	spec.Name = "ST Classic (Test)"
	spec.Neck.FretboardWood = "Rosewood"
	plan, err := plans.Generate(spec, plans.Options{RoutingOffsetMM: 3.175})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	return plan
}

func multiscaleTestPlan(t *testing.T) plans.Plan {
	t.Helper()
	spec, err := plans.FromDocumentJSON([]byte(`{
		"version": 1,
		"body": {"shape": "st", "wood": "Swamp Ash"},
		"neck": {"scale": 64.77, "nutWidth": 4.8, "endWidth": 6.6, "fretboard": {"frets": 24}},
		"hardware": {"bridge": "fixed", "pickups": ["humbucker", "none", "humbucker"]}
	}`))
	if err != nil {
		t.Fatalf("FromDocumentJSON failed: %v", err)
	}
	spec.Name = "Multiscale 7-String"
	spec.Strings = 7
	spec.Neck.Scale = plans.ScaleSpec{
		BassMM:            685.8, // 27.0 in
		TrebleMM:          647.7, // 25.5 in
		PerpendicularFret: 8,
	}
	spec.Notes = "Test multiscale routing & setup note."
	plan, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	return plan
}

func TestWritePDF_StructureXRefTilingAndDeterminism(t *testing.T) {
	plan := standardTestPlan(t)

	var buf1, buf2 bytes.Buffer
	if err := render.WritePDF(&buf1, plan); err != nil {
		t.Fatalf("first WritePDF failed: %v", err)
	}
	if err := render.WritePDF(&buf2, plan); err != nil {
		t.Fatalf("second WritePDF failed: %v", err)
	}

	pdf := buf1.Bytes()
	if !bytes.Equal(pdf, buf2.Bytes()) {
		t.Fatal("WritePDF output is not byte-for-byte deterministic")
	}

	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4\n")) {
		t.Fatalf("PDF missing %%PDF-1.4 header")
	}
	trimmed := bytes.TrimSpace(pdf)
	if !bytes.HasSuffix(trimmed, []byte("%%EOF")) {
		t.Fatalf("PDF missing %%EOF trailer")
	}

	// Verify A4 landscape MediaBox and multi-page Count > 1.
	if !bytes.Contains(pdf, []byte("/MediaBox [ 0 0 841.8898 595.2756 ]")) {
		t.Errorf("PDF missing exact A4 landscape MediaBox")
	}
	countMatch := regexp.MustCompile(`/Count (\d+)`).FindSubmatch(pdf)
	if len(countMatch) < 2 {
		t.Fatalf("PDF missing /Count in /Pages object")
	}
	pageCount, err := strconv.Atoi(string(countMatch[1]))
	if err != nil || pageCount <= 1 {
		t.Fatalf("expected multi-page tiling Count > 1 for full-size guitar, got %q", countMatch[1])
	}

	// Verify cover page elements, calibration check bar & 50 mm square, overlap dash, and 4 sheet sets.
	for _, want := range []string{
		"Production Build Plan",
		"PRINT AT 100% - DISABLE FIT TO PAGE",
		"SHEET INDEX",
		"100 mm CHECK BAR - VERIFY 1:1 SCALE",
		"283.4646",
		"50 mm CALIBRATION SQUARE",
		"141.7323",
		"WARNINGS",
		`FRONT Tile R1C1 \(Page 2 of `,
		`BACK \(MIRRORED\) Tile R1C1 \(Page `,
		`NECK / FRETBOARD Tile R1C1 \(Page `,
		`CAVITIES Tile R1C1 \(Page `,
		"[3 3] 0 d",
		" c\n",
		`ST Classic \(Test\)`,
	} {
		if !bytes.Contains(pdf, []byte(want)) {
			t.Errorf("PDF missing expected content %q", want)
		}
	}

	checkPDFXRef(t, pdf, pageCount)
}

func checkPDFXRef(t *testing.T, pdf []byte, pageCount int) {
	t.Helper()
	// Parse startxref and validate EVERY entry in the xref table.
	startxrefIdx := bytes.LastIndex(pdf, []byte("startxref\n"))
	if startxrefIdx < 0 {
		t.Fatalf("PDF missing startxref")
	}
	afterStart := string(pdf[startxrefIdx+len("startxref\n"):])
	lines := strings.Split(afterStart, "\n")
	if len(lines) < 2 {
		t.Fatalf("malformed startxref section: %q", afterStart)
	}
	xrefOffset, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil {
		t.Fatalf("invalid startxref offset %q: %v", lines[0], err)
	}
	if xrefOffset <= 0 || xrefOffset >= len(pdf) {
		t.Fatalf("startxref offset %d out of range [0, %d)", xrefOffset, len(pdf))
	}
	if !bytes.HasPrefix(pdf[xrefOffset:], []byte("xref\n")) {
		t.Fatalf("startxref offset %d does not point to xref table, got %q",
			xrefOffset, string(pdf[xrefOffset:minInt(len(pdf), xrefOffset+20)]))
	}

	xrefSection := string(pdf[xrefOffset:startxrefIdx])
	xrefLines := strings.Split(strings.TrimSpace(xrefSection), "\n")
	if len(xrefLines) < 4 {
		t.Fatalf("xref table too short: %q", xrefSection)
	}
	headerFields := strings.Fields(xrefLines[1])
	if len(headerFields) != 2 || headerFields[0] != "0" {
		t.Fatalf("unexpected xref subsection header: %q", xrefLines[1])
	}
	objCount, err := strconv.Atoi(headerFields[1])
	if err != nil {
		t.Fatalf("invalid xref object count %q: %v", headerFields[1], err)
	}
	if objCount != 1+3+2*pageCount {
		t.Fatalf("xref count = %d, want %d (1 free + 3 core + 2*%d pages)", objCount, 1+3+2*pageCount, pageCount)
	}

	// Entry 0 must be free entry.
	if xrefLines[2] != "0000000000 65535 f " {
		t.Errorf("xref entry 0 = %q, want %q", xrefLines[2], "0000000000 65535 f ")
	}

	checkPDFEntries(t, pdf, xrefLines, objCount)
}

func checkPDFEntries(t *testing.T, pdf []byte, xrefLines []string, objCount int) {
	t.Helper()
	// Verify every object 1..objCount-1 points to exact "N 0 obj\n".
	if len(xrefLines) < 2+objCount {
		t.Fatalf("xref lines count %d < expected %d", len(xrefLines), 2+objCount)
	}
	for id := 1; id < objCount; id++ {
		entry := xrefLines[2+id]
		fields := strings.Fields(entry)
		if len(fields) != 3 || fields[1] != "00000" || fields[2] != "n" {
			t.Fatalf("xref entry %d malformed: %q", id, entry)
		}
		off, err := strconv.Atoi(fields[0])
		if err != nil {
			t.Fatalf("xref entry %d invalid offset %q: %v", id, fields[0], err)
		}
		wantHeader := fmt.Sprintf("%d 0 obj\n", id)
		if off < 0 || off+len(wantHeader) > len(pdf) {
			t.Fatalf("xref entry %d offset %d out of bounds", id, off)
		}
		gotHeader := string(pdf[off : off+len(wantHeader)])
		if gotHeader != wantHeader {
			t.Errorf("xref entry %d offset %d points to %q, want %q", id, off, gotHeader, wantHeader)
		}
	}
}

func TestWriteBOM_SingleScaleAndDeterminism(t *testing.T) {
	plan := standardTestPlan(t)

	var buf1, buf2 bytes.Buffer
	if err := render.WriteBOM(&buf1, plan); err != nil {
		t.Fatalf("first WriteBOM failed: %v", err)
	}
	if err := render.WriteBOM(&buf2, plan); err != nil {
		t.Fatalf("second WriteBOM failed: %v", err)
	}

	bom := buf1.String()
	if bom != buf2.String() {
		t.Fatal("WriteBOM output is not byte-for-byte deterministic")
	}

	requiredSnippets := []string{
		"# ST Classic (Test) — Production BOM & Setup Sheet",
		"## Guitar Summary",
		"| Body Shape | st |",
		"| Body Wood | Alder |",
		"cm²)",
		"## Warnings & Shop Advisories",
		"- **trademark_advisory** (trademark):",
		"## Neck & Scale Specifications",
		"| Scale Length | 647.7 mm (25.5 in) |",
		"| Fret Count | 22 |",
		"| Nut Width | 42.8 mm (",
		"| Fretboard Wood | Rosewood |",
		"| Neck Wood | Roasted Maple |",
		"## Fret Position Table",
		"## Routing & Hardware Summary",
		"| Bridge Type | vintage_trem |",
		"| String Spacing at Bridge | 52.5 mm |",
		"| Tremolo Block Route | 22 x 74 mm (L x W), Depth 45 mm (through-body) |",
		"| Tremolo Spring Cavity | 110 x 58 mm (L x W), Depth 16 mm, Face: back |",
		"| Tremolo Claw Screws | 2 x Ø3 x 25 mm, Face: back |",
		"### Pickup Cavities",
		"| bridge | humbucker |",
		"| middle | single |",
		"| neck | single |",
		"| Control Cavity | Auto-shaped from controls (",
		"| Output Jack | face at (",
		"### Cover Plates & Screws",
		"| back-plate | back | 136 x 84 mm | 2.5 mm | 6 x Ø2.5 x 12 mm |",
		"## Bill of Materials (BOM) Checklist",
		"| Body Blank |",
		"| Neck Blank |",
		"| Fretboard Blank |",
		"| Truss Rod |",
		"| Fretwire |",
		"| Nut |",
		"| Bridge |",
		"| Pickups |",
		"| Pots / Controls |",
		"| Selector Switch |",
		"| Output Jack |",
		"| Tuners |",
		"| Cover Plate (back-plate) | 136 x 84 mm, back face, 2.5 mm recess | 1 | [ ] |",
		"| Cover Plate Screws (back-plate) | Ø2.5 x 12 mm | 6 | [ ] |",
		"| Strap Buttons & Hardware |",
		"## Luthier Setup Sheet",
		"| String Gauge & Tuning |",
		"| Neck Relief (at 7th fret) | ___ mm |",
		"| Nut Slot Heights | Bass: ___ mm / Treble: ___ mm |",
		"| Action at 12th Fret | Bass: ___ mm / Treble: ___ mm |",
		"| String Spacing at Bridge | ___ mm | Spec: 52.5 mm",
		"| Pickup Height (bridge — humbucker) | Bass: ___ mm / Treble: ___ mm |",
		"| Pickup Height (middle — single) | Bass: ___ mm / Treble: ___ mm |",
		"| Pickup Height (neck — single) | Bass: ___ mm / Treble: ___ mm |",
		"| Intonation Offset | ___ mm |",
		"| Cover Plate & Screws (back-plate) | ___ | Verify 136 x 84 mm (back face, 2.5 mm recess) & 6 x Ø2.5 x 12 mm screws seated flush |",
		"| Luthier Sign-off |",
		"## Trademark & Reference Advisory",
		"reference only",
		"registered brand trade dress",
	}
	for _, s := range requiredSnippets {
		if !strings.Contains(bom, s) {
			t.Errorf("BOM missing expected snippet %q", s)
		}
	}

	// Verify all fret rows 1..22 are present with exact FmtMM distance.
	for _, slot := range plan.Fretboard.Slots {
		prefix := fmt.Sprintf("| %d | %s |", slot.Number, render.FmtMM(slot.BassDistFromNutMM))
		if !strings.Contains(bom, prefix) {
			t.Errorf("BOM fret table missing row starting with %q", prefix)
		}
	}
}

func TestWriteBOM_MultiscaleAndNotes(t *testing.T) {
	plan := multiscaleTestPlan(t)

	var buf bytes.Buffer
	if err := render.WriteBOM(&buf, plan); err != nil {
		t.Fatalf("WriteBOM multiscale failed: %v", err)
	}
	bom := buf.String()

	for _, want := range []string{
		"| Bass Scale Length | 685.8 mm (27 in) |",
		"| Treble Scale Length | 647.7 mm (25.5 in) |",
		"| Perpendicular Fret | 8 |",
		"| String-Through Ferrules | 7 x Ø8 mm, Depth 8 mm, Face: back |",
		"| String Ferrules | Ø8 x 8 mm (back) | 7 | [ ] |",
		"| Fret | Center Dist from Nut (mm) | Bass Dist (mm) | Treble Dist (mm) | Fan Angle (deg) |",
		"### Build Notes",
		"Test multiscale routing & setup note.",
	} {
		if !strings.Contains(bom, want) {
			t.Errorf("multiscale BOM missing %q", want)
		}
	}

	for _, slot := range plan.Fretboard.Slots {
		center := (slot.BassDistFromNutMM + slot.TrebleDistFromNutMM) / 2.0
		rowPrefix := fmt.Sprintf("| %d | %s | %s | %s |",
			slot.Number,
			render.FmtMM(center),
			render.FmtMM(slot.BassDistFromNutMM),
			render.FmtMM(slot.TrebleDistFromNutMM))
		if !strings.Contains(bom, rowPrefix) {
			t.Errorf("multiscale BOM missing fret row %q", rowPrefix)
		}
	}
}

func TestWriteBOM_SeparatedSwitchAndEdgeJack(t *testing.T) {
	spec, err := plans.FromDocumentJSON([]byte(`{
		"version": 1,
		"body": {"shape": "lp", "wood": "Mahogany"},
		"neck": {"wood": "Mahogany", "scale": 62.865, "nutWidth": 4.3, "endWidth": 5.7, "fretboard": {"frets": 22}},
		"hardware": {"bridge": "fixed", "pickups": ["humbucker", "none", "humbucker"]}
	}`))
	if err != nil {
		t.Fatalf("FromDocumentJSON failed: %v", err)
	}
	spec.Name = "LP Custom (Test)"
	plan, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	var bomBuf bytes.Buffer
	if err := render.WriteBOM(&bomBuf, plan); err != nil {
		t.Fatalf("WriteBOM failed: %v", err)
	}
	bom := bomBuf.String()

	for _, want := range []string{
		"| Control Cavity | Auto-shaped from controls (",
		"| Switch Cavity | Separate round pocket at (",
		"| Output Jack | edge (side bore into rim) near (",
		"### Cover Plates & Screws",
		"| control-plate | back |",
		"4 x Ø2.5 x 12 mm |",
		"| switch-plate | back | Ø44 mm | 2.5 mm | 2 x Ø2.5 x 12 mm |",
		"| Cover Plate (control-plate) |",
		"| Cover Plate Screws (control-plate) | Ø2.5 x 12 mm | 4 | [ ] |",
		"| Cover Plate (switch-plate) | Ø44 mm, back face, 2.5 mm recess | 1 | [ ] |",
		"| Cover Plate Screws (switch-plate) | Ø2.5 x 12 mm | 2 | [ ] |",
		"| Wire Channel | ___ | wire channel: drill or route, maker's choice |",
		"| Cover Plate & Screws (control-plate) |",
		"| Cover Plate & Screws (switch-plate) |",
	} {
		if !strings.Contains(bom, want) {
			t.Errorf("LP BOM missing %q\nBOM:\n%s", want, bom)
		}
	}

	var pdfBuf bytes.Buffer
	if err := render.WritePDF(&pdfBuf, plan); err != nil {
		t.Fatalf("WritePDF for LP failed: %v", err)
	}
	if !bytes.Contains(pdfBuf.Bytes(), []byte("[4 2] 0 d")) {
		t.Errorf("LP PDF missing SWITCH_CAVITY dashed pattern [4 2] 0 d")
	}
}

func TestWriteBOMAndPDF_CustomShapeAndEmptyWarnings(t *testing.T) {
	spec := plans.Spec{
		Name:    "Custom Shape Build",
		Strings: 6,
		Body: plans.BodySpec{
			Shape:       "custom",
			ThicknessMM: 45.0,
			OutlineMode: "polygon",
			Outline: []plans.Point{
				{X: -520, Y: -180},
				{X: -50, Y: -180},
				{X: -50, Y: 180},
				{X: -520, Y: 180},
			},
		},
		Neck: plans.NeckSpec{
			Scale:           plans.ScaleSpec{LengthMM: 647.7},
			FretCount:       22,
			NutWidthMM:      42.8,
			EndWidthMM:      56.5,
			FretSlotDepthMM: 2.0,
			Pocket: plans.NeckPocketSpec{
				Center:         plans.Point{X: -120, Y: 0},
				LengthMM:       76.0,
				WidthMM:        56.0,
				CornerRadiusMM: 6.0,
				DepthMM:        16.0,
				HeelShape:      "rounded",
			},
		},
		Bridge: plans.BridgeSpec{
			Type:            "hardtail",
			Center:          plans.Point{X: -350, Y: 0},
			LengthMM:        39.0,
			WidthMM:         73.0,
			StringSpacingMM: 52.5,
		},
		ControlCavity: plans.ControlCavitySpec{
			Access:   "front",
			Center:   plans.Point{X: -330, Y: 100},
			LengthMM: 80.0,
			WidthMM:  60.0,
			DepthMM:  32.0,
		},
	}
	plan, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	plan.Warnings = nil

	var bomBuf bytes.Buffer
	if err := render.WriteBOM(&bomBuf, plan); err != nil {
		t.Fatalf("WriteBOM custom failed: %v", err)
	}
	bom := bomBuf.String()
	if !strings.Contains(bom, "## Warnings & Shop Advisories\n\n_No build warnings._") {
		t.Errorf("custom BOM with no warnings missing _No build warnings._:\n%s", bom)
	}
	if strings.Contains(bom, "Trademark & Reference Advisory") {
		t.Errorf("custom shape BOM should not contain Trademark & Reference Advisory")
	}

	var pdfBuf bytes.Buffer
	if err := render.WritePDF(&pdfBuf, plan); err != nil {
		t.Fatalf("WritePDF custom failed: %v", err)
	}
	if !bytes.Contains(pdfBuf.Bytes(), []byte("WARNINGS: None")) {
		t.Errorf("custom PDF with no warnings missing WARNINGS: None")
	}
}

func TestWarningDeduplication_BOMAndPDF(t *testing.T) {
	plan := standardTestPlan(t)
	dupMsg := "direct-mount cavity warning test message"
	plan.Warnings = []plans.Warning{
		{Code: "direct_mount_pickup", Category: "hardware", Element: "pickup-bridge-humbucker", Msg: dupMsg},
		{Code: "trademark_advisory", Category: "trademark", Element: "body-outline", Msg: "unique advisory"},
		{Code: "direct_mount_pickup", Category: "hardware", Element: "pickup-middle-single", Msg: dupMsg},
		{Code: "direct_mount_pickup", Category: "hardware", Element: "pickup-neck-single", Msg: dupMsg},
	}

	var bomBuf bytes.Buffer
	if err := render.WriteBOM(&bomBuf, plan); err != nil {
		t.Fatalf("WriteBOM failed: %v", err)
	}
	bom := bomBuf.String()
	wantBOMDup := "- **direct_mount_pickup** (hardware) (3x): " + dupMsg
	if strings.Count(bom, wantBOMDup) != 1 {
		t.Errorf("expected single deduplicated BOM line %q, got BOM:\n%s", wantBOMDup, bom)
	}
	if strings.Count(bom, "- **trademark_advisory** (trademark): unique advisory") != 1 {
		t.Errorf("expected un-grouped unique advisory in BOM:\n%s", bom)
	}

	var pdfBuf bytes.Buffer
	if err := render.WritePDF(&pdfBuf, plan); err != nil {
		t.Fatalf("WritePDF failed: %v", err)
	}
	pdf := pdfBuf.String()
	wantPDFDup := `- [direct_mount_pickup] \(3x\) ` + dupMsg
	if !strings.Contains(pdf, wantPDFDup) {
		t.Errorf("expected deduplicated PDF cover warning %q", wantPDFDup)
	}
	if strings.Contains(pdf, dupMsg) && strings.Count(pdf, dupMsg) != 1 {
		t.Errorf("expected deduplicated PDF cover warning once, found %d times", strings.Count(pdf, dupMsg))
	}
}

func TestDatumOptions_BOMAndPDF(t *testing.T) {
	spec, err := plans.FromDocumentJSON([]byte(`{
		"version": 1,
		"body": {"shape": "st"},
		"neck": {"scale": 64.77, "nutWidth": 4.28, "endWidth": 5.65, "fretboard": {"frets": 22}},
		"hardware": {"bridge": "tremolo", "pickups": ["humbucker", "single", "single"]}
	}`))
	if err != nil {
		t.Fatalf("FromDocumentJSON failed: %v", err)
	}

	cases := []struct {
		datum    string
		wantText string
	}{
		{plans.DatumCenterlineBridge, "| CNC Datum | centerline-bridge (origin (0, 0) at bridge saddle centerline;"},
		{plans.DatumCenterlineNut, "| CNC Datum | centerline-nut (origin (0, 0) at nut centerline;"},
		{plans.DatumNeckPocket, "| CNC Datum | neck-pocket (origin (0, 0) at neck pocket center;"},
	}

	for _, tc := range cases {
		t.Run(tc.datum, func(t *testing.T) {
			p, err := plans.Generate(spec, plans.Options{Datum: tc.datum})
			if err != nil {
				t.Fatalf("Generate(Datum=%q) failed: %v", tc.datum, err)
			}

			var bomBuf bytes.Buffer
			if err := render.WriteBOM(&bomBuf, p); err != nil {
				t.Fatalf("WriteBOM failed: %v", err)
			}
			if !strings.Contains(bomBuf.String(), tc.wantText) {
				t.Errorf("BOM missing %q\nBOM:\n%s", tc.wantText, bomBuf.String())
			}

			var pdfBuf bytes.Buffer
			if err := render.WritePDF(&pdfBuf, p); err != nil {
				t.Fatalf("WritePDF failed: %v", err)
			}
			if !bytes.Contains(pdfBuf.Bytes(), []byte("0.01 0.52 0.78 RG")) {
				t.Errorf("PDF missing DATUM layer stroke style for %q", tc.datum)
			}
		})
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
