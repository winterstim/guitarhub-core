package render_test

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
	"testing"

	plans "github.com/winterstim/guitarhub-core/plans"
	"github.com/winterstim/guitarhub-core/plans/render"
)

func testPlan(t *testing.T) plans.Plan {
	t.Helper()
	spec, err := plans.FromDocumentJSON([]byte(`{
		"version": 1,
		"body": {"shape": "st"},
		"neck": {"scale": 64.77, "nutWidth": 4.28, "endWidth": 5.65, "fretboard": {"frets": 22}},
		"hardware": {"bridge": "tremolo", "pickups": ["humbucker", "single", "single"]}
	}`))
	if err != nil {
		t.Fatalf("FromDocumentJSON failed: %v", err)
	}
	spec.Name = "Stratocaster & Test <Plan>"
	plan, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	return plan
}

type xmlSVG struct {
	XMLName xml.Name   `xml:"svg"`
	XMLNS   string     `xml:"xmlns,attr"`
	Width   string     `xml:"width,attr"`
	Height  string     `xml:"height,attr"`
	ViewBox string     `xml:"viewBox,attr"`
	Title   string     `xml:"title"`
	Style   string     `xml:"style"`
	Groups  []xmlGroup `xml:"g"`
}

type xmlGroup struct {
	ID        string        `xml:"id,attr"`
	Class     string        `xml:"class,attr"`
	Groups    []xmlGroup    `xml:"g"`
	Polygons  []xmlPoly     `xml:"polygon"`
	Polylines []xmlPoly     `xml:"polyline"`
	Circles   []xmlCircle   `xml:"circle"`
	Lines     []xmlLine     `xml:"line"`
	Texts     []xmlTextElem `xml:"text"`
}

type xmlPoly struct {
	Points    string `xml:"points,attr"`
	Name      string `xml:"data-name,attr"`
	DepthMM   string `xml:"data-depth-mm,attr"`
	Operation string `xml:"data-operation,attr"`
	Through   string `xml:"data-through,attr"`
}

type xmlCircle struct {
	CX         string `xml:"cx,attr"`
	CY         string `xml:"cy,attr"`
	R          string `xml:"r,attr"`
	Name       string `xml:"data-name,attr"`
	DiameterMM string `xml:"data-diameter-mm,attr"`
	DepthMM    string `xml:"data-depth-mm,attr"`
	EdgeMarker string `xml:"data-edge-marker,attr"`
}

type xmlLine struct {
	X1      string `xml:"x1,attr"`
	Y1      string `xml:"y1,attr"`
	X2      string `xml:"x2,attr"`
	Y2      string `xml:"y2,attr"`
	Name    string `xml:"data-name,attr"`
	DepthMM string `xml:"data-depth-mm,attr"`
}

type xmlTextElem struct {
	X        string `xml:"x,attr"`
	Y        string `xml:"y,attr"`
	FontSize string `xml:"font-size,attr"`
	Anchor   string `xml:"text-anchor,attr"`
	Value    string `xml:",chardata"`
}

func TestWriteSVG(t *testing.T) {
	plan := testPlan(t)

	var buf1, buf2 bytes.Buffer
	if err := render.WriteSVG(&buf1, plan); err != nil {
		t.Fatalf("WriteSVG first call failed: %v", err)
	}
	if err := render.WriteSVG(&buf2, plan); err != nil {
		t.Fatalf("WriteSVG second call failed: %v", err)
	}
	if !bytes.Equal(buf1.Bytes(), buf2.Bytes()) {
		t.Fatal("WriteSVG output is not byte-for-byte deterministic")
	}

	var doc xmlSVG
	if err := xml.Unmarshal(buf1.Bytes(), &doc); err != nil {
		t.Fatalf("SVG failed encoding/xml parse: %v\n%s", err, buf1.String())
	}

	if doc.XMLNS != "http://www.w3.org/2000/svg" {
		t.Errorf("xmlns = %q, want SVG namespace", doc.XMLNS)
	}
	if !strings.HasSuffix(doc.Width, "mm") || !strings.HasSuffix(doc.Height, "mm") {
		t.Errorf("width=%q height=%q must end with mm", doc.Width, doc.Height)
	}

	margin := 20.0
	gap := 40.0
	wantWidth := render.FmtMM(plan.Bounds.Width() + 2*margin)
	wantHeight := render.FmtMM(plan.Bounds.Height() + gap + plan.BodyBounds.Height() + 2*margin)
	wantMinX := render.FmtMM(plan.Bounds.MinX - plan.DatumOrigin.X - margin)
	wantMinY := render.FmtMM(plan.Bounds.MinY - plan.DatumOrigin.Y - margin)

	if doc.Width != wantWidth+"mm" {
		t.Errorf("width = %q, want %q", doc.Width, wantWidth+"mm")
	}
	if doc.Height != wantHeight+"mm" {
		t.Errorf("height = %q, want %q", doc.Height, wantHeight+"mm")
	}
	wantViewBox := fmt.Sprintf("%s %s %s %s", wantMinX, wantMinY, wantWidth, wantHeight)
	if doc.ViewBox != wantViewBox {
		t.Errorf("viewBox = %q, want %q", doc.ViewBox, wantViewBox)
	}
	if doc.Title != plan.Spec.Name {
		t.Errorf("title = %q, want %q", doc.Title, plan.Spec.Name)
	}

	if len(doc.Groups) != 2 || doc.Groups[0].ID != "TOP" || doc.Groups[1].ID != "BACK" {
		t.Fatalf("expected top-level groups [TOP BACK], got %+v", doc.Groups)
	}
	checkSVGTop(t, doc)
	checkSVGBack(t, doc, plan, gap)
}

func checkSVGTop(t *testing.T, doc xmlSVG) {
	t.Helper()
	topGroup := doc.Groups[0]

	wantLayers := []string{
		plans.LayerOutline,
		plans.LayerNeckPocket,
		plans.LayerPickupRoutes,
		plans.LayerControlCavity,
		plans.LayerControlPlate,
		plans.LayerSwitchCavity,
		plans.LayerBridge,
		plans.LayerTremBlockRoute,
		plans.LayerTremSpringCavity,
		plans.LayerBackPlate,
		plans.LayerStringFerrules,
		plans.LayerHoles,
		plans.LayerFretSlots,
		plans.LayerDatum,
		plans.LayerCenterline,
		plans.LayerText,
	}
	if len(topGroup.Groups) != len(wantLayers) {
		t.Fatalf("got %d <g> groups inside TOP, want %d", len(topGroup.Groups), len(wantLayers))
	}

	byID := make(map[string]xmlGroup, len(topGroup.Groups))
	for i, g := range topGroup.Groups {
		if g.ID != wantLayers[i] {
			t.Errorf("TOP group %d id = %q, want %q", i, g.ID, wantLayers[i])
		}
		if g.Class != "layer-"+wantLayers[i] {
			t.Errorf("TOP group %d class = %q, want %q", i, g.Class, "layer-"+wantLayers[i])
		}
		if !strings.Contains(doc.Style, ".layer-"+wantLayers[i]) {
			t.Errorf("style missing rule for .layer-%s", wantLayers[i])
		}
		byID[g.ID] = g
	}

	checkSVGTopLayers(t, byID)
}

func checkSVGTopLayers(t *testing.T, byID map[string]xmlGroup) {
	t.Helper()
	// Back-face-only layers must be empty inside TOP.
	if len(byID[plans.LayerTremSpringCavity].Polygons) != 0 {
		t.Errorf("expected no polygons in TOP TREM_SPRING_CAVITY, got %d", len(byID[plans.LayerTremSpringCavity].Polygons))
	}
	if len(byID[plans.LayerBackPlate].Polygons) != 0 || len(byID[plans.LayerBackPlate].Circles) != 0 {
		t.Errorf("expected no geometry in TOP BACK_PLATE, got %+v", byID[plans.LayerBackPlate])
	}

	outline := byID[plans.LayerOutline]
	if len(outline.Polygons) != 1 {
		t.Fatalf("expected 1 polygon in OUTLINE, got %d", len(outline.Polygons))
	}
	if outline.Polygons[0].Through != "true" || outline.Polygons[0].Operation != "profile" {
		t.Errorf("unexpected outline polygon metadata: %+v", outline.Polygons[0])
	}

	if len(byID[plans.LayerHoles].Circles) == 0 {
		t.Error("expected at least 1 circle in HOLES layer")
	}
	if len(byID[plans.LayerFretSlots].Lines) != 23 {
		t.Errorf("expected 23 lines in FRET_SLOTS, got %d", len(byID[plans.LayerFretSlots].Lines))
	}
	checkSVGDatum(t, byID[plans.LayerDatum])
	if len(byID[plans.LayerCenterline].Lines) != 1 {
		t.Errorf("expected 1 line in CENTERLINE, got %d", len(byID[plans.LayerCenterline].Lines))
	}
	if len(byID[plans.LayerText].Texts) == 0 {
		t.Error("expected text elements in TEXT layer")
	}
}

func checkSVGDatum(t *testing.T, datumGrp xmlGroup) {
	t.Helper()
	if len(datumGrp.Lines) != 2 || len(datumGrp.Circles) != 1 {
		t.Errorf("expected 2 cross lines and 1 circle in DATUM, got %+v", datumGrp)
	} else {
		if datumGrp.Circles[0].CX != "0" || datumGrp.Circles[0].CY != "0" {
			t.Errorf("expected DATUM circle centered at (0, 0), got (%s, %s)", datumGrp.Circles[0].CX, datumGrp.Circles[0].CY)
		}
		if datumGrp.Lines[0].X1 != "-6" || datumGrp.Lines[0].X2 != "6" || datumGrp.Lines[0].Y1 != "0" {
			t.Errorf("unexpected DATUM cross-x line: %+v", datumGrp.Lines[0])
		}
		if datumGrp.Lines[1].Y1 != "-6" || datumGrp.Lines[1].Y2 != "6" || datumGrp.Lines[1].X1 != "0" {
			t.Errorf("unexpected DATUM cross-y line: %+v", datumGrp.Lines[1])
		}
	}
}

func checkSVGBack(t *testing.T, doc xmlSVG, plan plans.Plan, gap float64) {
	t.Helper()
	backGroup := doc.Groups[1]
	backByID := make(map[string]xmlGroup, len(backGroup.Groups))
	for _, g := range backGroup.Groups {
		backByID[g.ID] = g
	}
	if txtGrp, ok := backByID["BACK-TEXT"]; !ok || len(txtGrp.Texts) == 0 || txtGrp.Texts[0].Value != "BACK VIEW (MIRRORED)" {
		t.Errorf("expected BACK VIEW (MIRRORED) header text in BACK-TEXT, got %+v", txtGrp)
	}
	if len(backByID["BACK-OUTLINE"].Polygons) != 1 {
		t.Errorf("expected 1 mirrored polygon in BACK-OUTLINE, got %d", len(backByID["BACK-OUTLINE"].Polygons))
	}
	if len(backByID["BACK-TREM_BLOCK_ROUTE"].Polygons) != 1 {
		t.Errorf("expected 1 through route in BACK-TREM_BLOCK_ROUTE, got %d", len(backByID["BACK-TREM_BLOCK_ROUTE"].Polygons))
	}
	if len(backByID["BACK-TREM_SPRING_CAVITY"].Polygons) != 1 || len(backByID["BACK-TREM_SPRING_CAVITY"].Circles) != 2 {
		t.Errorf("expected 1 rear cavity and 2 claw holes in BACK-TREM_SPRING_CAVITY, got %+v", backByID["BACK-TREM_SPRING_CAVITY"])
	}
	if len(backByID["BACK-BACK_PLATE"].Polygons) != 1 || len(backByID["BACK-BACK_PLATE"].Circles) != 6 {
		t.Errorf("expected 1 plate and 6 screws in BACK-BACK_PLATE, got %+v", backByID["BACK-BACK_PLATE"])
	}
	if len(backByID["BACK-HOLES"].Circles) == 0 {
		t.Error("expected mirrored through-holes in BACK-HOLES")
	}
	checkSVGBackControls(t, backByID, plan, gap)
}

func checkSVGBackControls(t *testing.T, backByID map[string]xmlGroup, plan plans.Plan, gap float64) {
	t.Helper()
	for _, c := range backByID["BACK-HOLES"].Circles {
		if strings.HasPrefix(c.Name, "knob-") || strings.HasPrefix(c.Name, "switch-") {
			t.Errorf("front-routed plan must not render control hole %q in BACK-HOLES", c.Name)
		}
	}
	if g, ok := backByID["BACK-CONTROL_CAVITY"]; ok && len(g.Polygons) > 0 {
		t.Errorf("front-routed plan must not render BACK-CONTROL_CAVITY, got %+v", g)
	}
	if g, ok := backByID["BACK-CONTROL_PLATE"]; ok && (len(g.Polygons) > 0 || len(g.Circles) > 0) {
		t.Errorf("front-routed plan must not render BACK-CONTROL_PLATE, got %+v", g)
	}
	wantBackCenterY := render.FmtMM((plan.Bounds.MaxY - plan.DatumOrigin.Y) + gap + plan.BodyBounds.MaxY)
	if cl := backByID["BACK-CENTERLINE"]; len(cl.Lines) != 1 || cl.Lines[0].Y1 != wantBackCenterY {
		t.Errorf("expected mirrored centerline at y=%s, got %+v", wantBackCenterY, cl)
	}
}

func TestWriteSVG_OpenPolylineAndInvalidBounds(t *testing.T) {
	p := plans.Plan{
		Spec: plans.Spec{Name: "Open & Degenerate"},
		Layers: []plans.Layer{
			{
				Name:    plans.LayerOutline,
				DepthMM: 10,
				Routes: []plans.Route{
					{
						Name:      "open-cut",
						Points:    []plans.Point{{X: 0, Y: 0}, {X: 10, Y: 5}},
						Closed:    false,
						DepthMM:   10,
						Operation: "slot",
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := render.WriteSVG(&buf, p); err != nil {
		t.Fatalf("WriteSVG failed: %v", err)
	}
	var doc xmlSVG
	if err := xml.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("xml.Unmarshal failed: %v", err)
	}
	if doc.Width != "40mm" || doc.Height != "40mm" {
		t.Errorf("expected guarded 40mm x 40mm viewport, got %s x %s", doc.Width, doc.Height)
	}
	if len(doc.Groups) != 1 || doc.Groups[0].ID != "TOP" || len(doc.Groups[0].Groups) != 1 || len(doc.Groups[0].Groups[0].Polylines) != 1 {
		t.Fatalf("expected 1 open polyline in TOP/OUTLINE, got %+v", doc.Groups)
	}
}

func TestWriteSVG_EdgeJackMarkerAndSwitchCavity(t *testing.T) {
	spec, err := plans.FromDocumentJSON([]byte(`{
		"version": 1,
		"body": {"shape": "lp"},
		"neck": {"scale": 62.865, "nutWidth": 4.3, "endWidth": 5.7, "fretboard": {"frets": 22}},
		"hardware": {"bridge": "fixed", "pickups": ["humbucker", "none", "humbucker"]}
	}`))
	if err != nil {
		t.Fatalf("FromDocumentJSON failed: %v", err)
	}
	plan, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	var svgBuf bytes.Buffer
	if err := render.WriteSVG(&svgBuf, plan); err != nil {
		t.Fatalf("WriteSVG failed: %v", err)
	}
	if !strings.Contains(svgBuf.String(), `data-edge-marker="true"`) {
		t.Error(`SVG missing data-edge-marker="true" for LP edge jack`)
	}

	var doc xmlSVG
	if err := xml.Unmarshal(svgBuf.Bytes(), &doc); err != nil {
		t.Fatalf("SVG xml.Unmarshal failed: %v", err)
	}

	foundEdgeMarker := hasSVGCircle(doc, "TOP", plans.LayerHoles, func(c xmlCircle) bool { return c.Name == "jack-edge-marker" && c.EdgeMarker == "true" })
	foundSwitchCavity := hasSVGPolygon(doc, "BACK", "BACK-"+plans.LayerSwitchCavity)
	foundRearControlCavity := hasSVGPolygon(doc, "BACK", "BACK-"+plans.LayerControlCavity)
	foundRearControlPlate := hasSVGPolygon(doc, "BACK", "BACK-"+plans.LayerControlPlate)
	foundRearPotHole := hasSVGCircle(doc, "BACK", "BACK-"+plans.LayerHoles, func(c xmlCircle) bool { return strings.HasPrefix(c.Name, "knob-") })

	if !foundEdgeMarker {
		t.Error(`expected circle "jack-edge-marker" with data-edge-marker="true" in TOP/HOLES`)
	}
	if !foundSwitchCavity {
		t.Error("expected switch-cavity polygon in BACK/BACK-SWITCH_CAVITY layer")
	}
	if !foundRearControlCavity || !foundRearControlPlate || !foundRearPotHole {
		t.Errorf("expected rear control cavity (%v), plate (%v), and pot holes (%v) in BACK view for LP",
			foundRearControlCavity, foundRearControlPlate, foundRearPotHole)
	}

	var dxfBuf bytes.Buffer
	if err := render.WriteDXF(&dxfBuf, plan); err != nil {
		t.Fatalf("WriteDXF failed: %v", err)
	}
	for _, wantDXFLayer := range []string{"BACK_SWITCH_CAVITY_", "BACK_CONTROL_CAVITY_", "BACK_CONTROL_PLATE_"} {
		if !strings.Contains(dxfBuf.String(), wantDXFLayer) {
			t.Errorf("DXF missing %s layer for LP plan", wantDXFLayer)
		}
	}
}

func hasSVGCircle(doc xmlSVG, view, layer string, matches func(xmlCircle) bool) bool {
	for _, top := range doc.Groups {
		if top.ID != view {
			continue
		}
		for _, group := range top.Groups {
			if group.ID != layer {
				continue
			}
			for _, circle := range group.Circles {
				if matches(circle) {
					return true
				}
			}
		}
	}
	return false
}

func hasSVGPolygon(doc xmlSVG, view, layer string) bool {
	for _, top := range doc.Groups {
		if top.ID != view {
			continue
		}
		for _, group := range top.Groups {
			if group.ID == layer && len(group.Polygons) > 0 {
				return true
			}
		}
	}
	return false
}

type dxfPair struct {
	code  string
	value string
}

func parseDXFPairs(t *testing.T, data string) []dxfPair {
	t.Helper()
	if strings.Contains(data, "\r") {
		t.Fatal("DXF output contains carriage return; expected \\n line endings only")
	}
	trimmed := strings.TrimSuffix(data, "\n")
	lines := strings.Split(trimmed, "\n")
	if len(lines)%2 != 0 {
		t.Fatalf("expected even number of DXF lines (code/value pairs), got %d", len(lines))
	}
	pairs := make([]dxfPair, 0, len(lines)/2)
	for i := 0; i < len(lines); i += 2 {
		pairs = append(pairs, dxfPair{code: lines[i], value: lines[i+1]})
	}
	return pairs
}

func TestWriteDXF(t *testing.T) {
	plan := testPlan(t)
	// Inject a newline in a text item to confirm DXF strips newlines.
	for i := range plan.Layers {
		if plan.Layers[i].Name == plans.LayerText && len(plan.Layers[i].Texts) > 0 {
			plan.Layers[i].Texts[0].Text = "Line1\nLine2\r\nLine3"
		}
	}

	var buf1, buf2 bytes.Buffer
	if err := render.WriteDXF(&buf1, plan); err != nil {
		t.Fatalf("WriteDXF first call failed: %v", err)
	}
	if err := render.WriteDXF(&buf2, plan); err != nil {
		t.Fatalf("WriteDXF second call failed: %v", err)
	}
	if !bytes.Equal(buf1.Bytes(), buf2.Bytes()) {
		t.Fatal("WriteDXF output is not byte-for-byte deterministic")
	}

	dxf := buf1.String()
	pairs := parseDXFPairs(t, dxf)

	if len(pairs) == 0 || pairs[len(pairs)-1] != (dxfPair{code: "0", value: "EOF"}) {
		t.Fatalf("expected DXF to end with 0/EOF, got %+v", pairs[len(pairs)-1])
	}

	checkDXFHeader(t, pairs)

	checkDXFLayers(t, pairs, plan)

	checkDXFPolyline(t, pairs)

	// Empty DXFVersion must default to R12.
	var defaultBuf bytes.Buffer
	if err := render.WriteDXFVersion(&defaultBuf, plan, ""); err != nil {
		t.Fatalf("WriteDXFVersion(\"\") failed: %v", err)
	}
	if !bytes.Equal(buf1.Bytes(), defaultBuf.Bytes()) {
		t.Error("WriteDXFVersion with empty version did not match WriteDXF (R12)")
	}

	// Unsupported DXFVersion must return an error.
	var badBuf bytes.Buffer
	if err := render.WriteDXFVersion(&badBuf, plan, render.DXFVersion("2018")); err == nil {
		t.Error("expected error for unsupported DXFVersion")
	}
}

func checkDXFHeader(t *testing.T, pairs []dxfPair) {
	t.Helper()
	for _, sec := range []string{"HEADER", "TABLES", "ENTITIES"} {
		if !hasDXFPair(pairs, "2", sec) {
			t.Errorf("missing DXF section %s", sec)
		}
	}

	if v, ok := findDXFHeaderValue(pairs, "$ACADVER", "1"); !ok || v != "AC1009" {
		t.Errorf("$ACADVER = %q (ok=%v), want AC1009", v, ok)
	}
	if v, ok := findDXFHeaderValue(pairs, "$INSUNITS", "70"); !ok || v != "4" {
		t.Errorf("$INSUNITS = %q (ok=%v), want 4", v, ok)
	}
	if v, ok := findDXFHeaderValue(pairs, "$MEASUREMENT", "70"); !ok || v != "1" {
		t.Errorf("$MEASUREMENT = %q (ok=%v), want 1", v, ok)
	}
	if !hasDXFPair(pairs, "9", "$EXTMIN") || !hasDXFPair(pairs, "9", "$EXTMAX") {
		t.Error("missing $EXTMIN or $EXTMAX in HEADER")
	}

	// Verify LTYPE table entries.
	if !hasDXFPair(pairs, "2", "CONTINUOUS") || !hasDXFPair(pairs, "2", "CENTER") {
		t.Error("missing CONTINUOUS or CENTER in LTYPE table")
	}
}

func checkDXFPolyline(t *testing.T, pairs []dxfPair) {
	t.Helper()
	// Verify native R12 POLYLINE/VERTEX/SEQEND sequence structure.
	foundPolylineSeq := false
	for i := 0; i+12 < len(pairs); i++ {
		if isDXFPolyline(pairs[i:]) {
			foundPolylineSeq = true
			break
		}
	}
	if !foundPolylineSeq {
		t.Error("expected native R12 POLYLINE -> VERTEX pair structure")
	}

	if !hasDXFPair(pairs, "1", "Line1Line2Line3") {
		t.Error("expected TEXT entity with newlines stripped")
	}
}

func isDXFPolyline(pairs []dxfPair) bool {
	return pairs[0] == (dxfPair{"0", "POLYLINE"}) &&
		pairs[1].code == "8" &&
		pairs[2] == (dxfPair{"66", "1"}) &&
		pairs[3].code == "70" &&
		pairs[4] == (dxfPair{"10", "0"}) &&
		pairs[5] == (dxfPair{"20", "0"}) &&
		pairs[6] == (dxfPair{"30", "0"}) &&
		pairs[7] == (dxfPair{"0", "VERTEX"}) &&
		pairs[8] == (dxfPair{"8", pairs[1].value}) &&
		pairs[9].code == "10" &&
		pairs[10].code == "20" &&
		pairs[11] == (dxfPair{"30", "0"})
}

func checkDXFLayers(t *testing.T, pairs []dxfPair, plan plans.Plan) {
	t.Helper()
	// Collect declared LAYER table names and verify deterministic sorted order.
	declaredLayers := dxfDeclaredLayers(pairs)

	if len(declaredLayers) == 0 {
		t.Fatal("no layers declared in DXF LAYER table")
	}
	for i := 1; i < len(declaredLayers); i++ {
		if declaredLayers[i-1] >= declaredLayers[i] {
			t.Fatalf("LAYER table not strictly sorted/unique: %v", declaredLayers)
		}
	}

	declaredSet := make(map[string]bool, len(declaredLayers))
	for _, name := range declaredLayers {
		declaredSet[name] = true
	}

	neckPocketLayer, _ := plan.Layer(plans.LayerNeckPocket)
	wantNeckLayer := render.DXFLayerName(plans.LayerNeckPocket, neckPocketLayer.DepthMM, false)
	tremSpringLayer, _ := plan.Layer(plans.LayerTremSpringCavity)
	wantTremSpringLayer := render.DXFLayerNameForFace(plans.LayerTremSpringCavity, plans.FaceBack, tremSpringLayer.DepthMM, false)
	for _, want := range []string{
		"OUTLINE_THROUGH",
		wantNeckLayer,
		"BRIDGE_REF",
		"TREM_BLOCK_ROUTE_THROUGH",
		wantTremSpringLayer,
		"BACK_PLATE_D2_5MM",
		"BACK_PLATE_D12MM",
		"DATUM",
		"CENTERLINE",
		"TEXT",
	} {
		if !declaredSet[want] {
			t.Errorf("expected DXF layer %q to be declared; got %v", want, declaredLayers)
		}
	}

	for _, ent := range []string{"POLYLINE", "VERTEX", "SEQEND", "LINE", "CIRCLE", "TEXT"} {
		if !hasDXFPair(pairs, "0", ent) {
			t.Errorf("expected entity type %s in R12 ENTITIES section", ent)
		}
	}
	if hasDXFPair(pairs, "0", "LWPOLYLINE") {
		t.Error("did not expect LWPOLYLINE in DXF R12 output")
	}
}

func dxfDeclaredLayers(pairs []dxfPair) []string {
	var declaredLayers []string
	inLayerTable := false
	for i := 0; i < len(pairs); i++ {
		if pairs[i] == (dxfPair{"0", "TABLE"}) && i+1 < len(pairs) && pairs[i+1] == (dxfPair{"2", "LAYER"}) {
			inLayerTable = true
			continue
		}
		if inLayerTable && pairs[i] == (dxfPair{"0", "ENDTAB"}) {
			break
		}
		if inLayerTable && pairs[i] == (dxfPair{"0", "LAYER"}) && i+1 < len(pairs) && pairs[i+1].code == "2" {
			declaredLayers = append(declaredLayers, pairs[i+1].value)
		}
	}

	return declaredLayers
}

func TestWriteDXFVersion_2000(t *testing.T) {
	plan := testPlan(t)

	var buf1, buf2 bytes.Buffer
	if err := render.WriteDXFVersion(&buf1, plan, render.DXFVersion2000); err != nil {
		t.Fatalf("WriteDXFVersion(2000) first call failed: %v", err)
	}
	if err := render.WriteDXFVersion(&buf2, plan, render.DXFVersion2000); err != nil {
		t.Fatalf("WriteDXFVersion(2000) second call failed: %v", err)
	}
	if !bytes.Equal(buf1.Bytes(), buf2.Bytes()) {
		t.Fatal("WriteDXFVersion(2000) output is not byte-for-byte deterministic")
	}

	pairs := parseDXFPairs(t, buf1.String())
	if len(pairs) == 0 || pairs[len(pairs)-1] != (dxfPair{code: "0", value: "EOF"}) {
		t.Fatalf("expected DXF to end with 0/EOF, got %+v", pairs[len(pairs)-1])
	}

	var acadVer string
	for i := 0; i+1 < len(pairs); i++ {
		if pairs[i].code == "9" && pairs[i].value == "$ACADVER" && pairs[i+1].code == "1" {
			acadVer = pairs[i+1].value
			break
		}
	}
	if acadVer != "AC1015" {
		t.Errorf("$ACADVER = %q, want AC1015", acadVer)
	}

	for _, ent := range []string{"LWPOLYLINE", "LINE", "CIRCLE", "TEXT"} {
		if !hasDXFPair(pairs, "0", ent) {
			t.Errorf("expected entity type %s in DXF 2000 ENTITIES section", ent)
		}
	}
	for _, legacy := range []string{"POLYLINE", "VERTEX", "SEQEND"} {
		if hasDXFPair(pairs, "0", legacy) {
			t.Errorf("did not expect R12 entity %s in DXF 2000 output", legacy)
		}
	}
}

func TestDXFLayerStyles(t *testing.T) {
	cases := []struct {
		layerName string
		face      string
		depthMM   float64
		through   bool
		style     render.LayerStyle
		want      string
	}{
		{plans.LayerOutline, plans.FaceTop, 45, true, render.LayerStyleGeneric, "OUTLINE_THROUGH"},
		{plans.LayerNeckPocket, plans.FaceTop, 16, false, render.LayerStyleGeneric, "NECK_POCKET_D16MM"},
		{plans.LayerTremSpringCavity, plans.FaceBack, 16, false, render.LayerStyleGeneric, "BACK_TREM_SPRING_CAVITY_D16MM"},
		{plans.LayerBridge, plans.FaceTop, 0, false, render.LayerStyleGeneric, "BRIDGE_REF"},
		{plans.LayerDatum, plans.FaceTop, 0, false, render.LayerStyleGeneric, "DATUM"},

		{plans.LayerOutline, plans.FaceTop, 45, true, render.LayerStyleVCarve, "Profile_Outline_Through"},
		{plans.LayerNeckPocket, plans.FaceTop, 16, false, render.LayerStyleVCarve, "Pocket_Neck_16mm"},
		{plans.LayerPickupRoutes, plans.FaceTop, 22, false, render.LayerStyleVCarve, "Pocket_Pickups_22mm"},
		{plans.LayerControlCavity, plans.FaceTop, 35, false, render.LayerStyleVCarve, "Pocket_Control_35mm"},
		{plans.LayerSwitchCavity, plans.FaceBack, 34, false, render.LayerStyleVCarve, "Back_Pocket_Switch_34mm"},
		{plans.LayerTremBlockRoute, plans.FaceTop, 45, true, render.LayerStyleVCarve, "Profile_TremBlock_Through"},
		{plans.LayerTremSpringCavity, plans.FaceBack, 16, false, render.LayerStyleVCarve, "Back_Pocket_TremSpring_16mm"},
		{plans.LayerBackPlate, plans.FaceBack, 2.5, false, render.LayerStyleVCarve, "Back_Rabbet_BackPlate_2_5mm"},
		{plans.LayerControlPlate, plans.FaceBack, 2.5, false, render.LayerStyleVCarve, "Back_Rabbet_ControlPlate_2_5mm"},
		{plans.LayerStringFerrules, plans.FaceBack, 8, false, render.LayerStyleVCarve, "Back_Drill_Ferrules_8mm"},
		{plans.LayerHoles, plans.FaceTop, 45, true, render.LayerStyleVCarve, "Drill_Holes_Through"},
		{plans.LayerHoles, plans.FaceTop, 28, false, render.LayerStyleVCarve, "Drill_Holes_28mm"},
		{plans.LayerHoles, plans.FaceTop, 0, false, render.LayerStyleVCarve, "Ref_Holes"},
		{plans.LayerFretSlots, plans.FaceTop, 2, false, render.LayerStyleVCarve, "Slot_Frets_2mm"},
		{plans.LayerBridge, plans.FaceTop, 0, false, render.LayerStyleVCarve, "Ref_Bridge"},
		{plans.LayerCenterline, plans.FaceTop, 0, false, render.LayerStyleVCarve, "Ref_Centerline"},
		{plans.LayerDatum, plans.FaceTop, 0, false, render.LayerStyleVCarve, "Ref_Datum"},
		{plans.LayerText, plans.FaceTop, 0, false, render.LayerStyleVCarve, "Ref_Text"},

		{plans.LayerOutline, plans.FaceTop, 45, true, render.LayerStyleFusion, "Body_Outline"},
		{plans.LayerNeckPocket, plans.FaceTop, 16, false, render.LayerStyleFusion, "Neck_Pocket_16mm"},
		{plans.LayerPickupRoutes, plans.FaceTop, 22, false, render.LayerStyleFusion, "Pickup_Cavities_22mm"},
		{plans.LayerControlCavity, plans.FaceTop, 35, false, render.LayerStyleFusion, "Control_Cavity_35mm"},
		{plans.LayerSwitchCavity, plans.FaceBack, 34, false, render.LayerStyleFusion, "Back_Switch_Cavity_34mm"},
		{plans.LayerTremBlockRoute, plans.FaceTop, 45, true, render.LayerStyleFusion, "Trem_Block_Through"},
		{plans.LayerTremSpringCavity, plans.FaceBack, 16, false, render.LayerStyleFusion, "Back_Trem_Spring_16mm"},
		{plans.LayerBackPlate, plans.FaceBack, 2.5, false, render.LayerStyleFusion, "Back_Plate_2_5mm"},
		{plans.LayerControlPlate, plans.FaceBack, 2.5, false, render.LayerStyleFusion, "Back_Control_Plate_2_5mm"},
		{plans.LayerStringFerrules, plans.FaceBack, 8, false, render.LayerStyleFusion, "Back_Ferrules_8mm"},
		{plans.LayerHoles, plans.FaceTop, 45, true, render.LayerStyleFusion, "Drill_Holes_Through"},
		{plans.LayerHoles, plans.FaceTop, 28, false, render.LayerStyleFusion, "Drill_Holes_28mm"},
		{plans.LayerHoles, plans.FaceTop, 0, false, render.LayerStyleFusion, "Holes_Ref"},
		{plans.LayerFretSlots, plans.FaceTop, 2, false, render.LayerStyleFusion, "Fret_Slots_2mm"},
		{plans.LayerBridge, plans.FaceTop, 0, false, render.LayerStyleFusion, "Bridge_Ref"},
		{plans.LayerCenterline, plans.FaceTop, 0, false, render.LayerStyleFusion, "Centerline"},
		{plans.LayerDatum, plans.FaceTop, 0, false, render.LayerStyleFusion, "Datum"},
		{plans.LayerText, plans.FaceTop, 0, false, render.LayerStyleFusion, "Annotations"},
	}

	for _, tc := range cases {
		got := render.DXFLayerNameWithStyle(tc.layerName, tc.face, tc.depthMM, tc.through, tc.style)
		if got != tc.want {
			t.Errorf("DXFLayerNameWithStyle(%q, %q, %v, %v, %q) = %q, want %q",
				tc.layerName, tc.face, tc.depthMM, tc.through, tc.style, got, tc.want)
		}
	}

	plan := testPlan(t)
	var vcarveBuf bytes.Buffer
	if err := render.WriteDXFWithOptions(&vcarveBuf, plan, render.DXFOptions{
		Version:    render.DXFVersion2000,
		LayerStyle: render.LayerStyleVCarve,
	}); err != nil {
		t.Fatalf("WriteDXFWithOptions(vcarve) failed: %v", err)
	}
	for _, want := range []string{"Profile_Outline_Through", "Pocket_Neck_16mm", "Back_Pocket_TremSpring_16mm", "Ref_Datum"} {
		if !strings.Contains(vcarveBuf.String(), want) {
			t.Errorf("vcarve DXF missing layer %q", want)
		}
	}

	var fusionBuf bytes.Buffer
	if err := render.WriteDXFWithOptions(&fusionBuf, plan, render.DXFOptions{
		Version:    render.DXFVersionR12,
		LayerStyle: render.LayerStyleFusion,
	}); err != nil {
		t.Fatalf("WriteDXFWithOptions(fusion) failed: %v", err)
	}
	for _, want := range []string{"Body_Outline", "Neck_Pocket_16mm", "Back_Trem_Spring_16mm", "Datum", "Annotations"} {
		if !strings.Contains(fusionBuf.String(), want) {
			t.Errorf("fusion DXF missing layer %q", want)
		}
	}

	var badBuf bytes.Buffer
	if err := render.WriteDXFWithOptions(&badBuf, plan, render.DXFOptions{LayerStyle: render.LayerStyle("rhinocam")}); err == nil {
		t.Error("expected error for unsupported LayerStyle")
	}
}

func TestDatumOptions_DXFAndSVG(t *testing.T) {
	spec, err := plans.FromDocumentJSON([]byte(`{
		"version": 1,
		"body": {"shape": "st"},
		"neck": {"scale": 64.77, "nutWidth": 4.28, "endWidth": 5.65, "fretboard": {"frets": 22}},
		"hardware": {"bridge": "tremolo", "pickups": ["humbucker", "single", "single"]}
	}`))
	if err != nil {
		t.Fatalf("FromDocumentJSON failed: %v", err)
	}

	for _, datum := range []string{plans.DatumCenterlineBridge, plans.DatumCenterlineNut, plans.DatumNeckPocket} {
		t.Run(datum, func(t *testing.T) { checkDatumOutput(t, spec, datum) })
	}
}

func checkDatumOutput(t *testing.T, spec plans.Spec, datum string) {
	t.Helper()

	p, err := plans.Generate(spec, plans.Options{Datum: datum})
	if err != nil {
		t.Fatalf("Generate(Datum=%q) failed: %v", datum, err)
	}

	var svgBuf bytes.Buffer
	if err := render.WriteSVG(&svgBuf, p); err != nil {
		t.Fatalf("WriteSVG failed: %v", err)
	}
	var doc xmlSVG
	if err := xml.Unmarshal(svgBuf.Bytes(), &doc); err != nil {
		t.Fatalf("SVG xml.Unmarshal failed: %v", err)
	}
	var foundDatum bool
	for _, g := range doc.Groups[0].Groups {
		if g.ID == plans.LayerDatum {
			foundDatum = true
			if len(g.Circles) != 1 || g.Circles[0].CX != "0" || g.Circles[0].CY != "0" {
				t.Errorf("SVG DATUM circle = %+v, want cx=0 cy=0", g.Circles)
			}
			if len(g.Lines) != 2 || g.Lines[0].X1 != "-6" || g.Lines[0].X2 != "6" {
				t.Errorf("SVG DATUM lines = %+v, want cross centered at (0, 0)", g.Lines)
			}
		}
	}
	if !foundDatum {
		t.Error("SVG missing DATUM group")
	}

	checkDatumDXF(t, p)
}

func checkDatumDXF(t *testing.T, p plans.Plan) {
	t.Helper()
	var dxfBuf bytes.Buffer
	if err := render.WriteDXF(&dxfBuf, p); err != nil {
		t.Fatalf("WriteDXF failed: %v", err)
	}
	pairs := parseDXFPairs(t, dxfBuf.String())
	var extMinX, extMinY string
	var foundDXFDatumCircle bool
	for i := 0; i < len(pairs); i++ {
		if pairs[i] == (dxfPair{"9", "$EXTMIN"}) && i+2 < len(pairs) {
			extMinX = pairs[i+1].value
			extMinY = pairs[i+2].value
		}
		if pairs[i] == (dxfPair{"0", "CIRCLE"}) && i+5 < len(pairs) && pairs[i+1] == (dxfPair{"8", "DATUM"}) {
			if pairs[i+2].value == "0" && pairs[i+3].value == "0" {
				foundDXFDatumCircle = true
			}
		}
	}
	if !foundDXFDatumCircle {
		t.Error("DXF missing CIRCLE on DATUM layer at (0, 0)")
	}
	wantExtMinX := render.FmtMM(p.Bounds.MinX - p.DatumOrigin.X)
	wantExtMinY := render.FmtMM(p.Bounds.MinY - p.DatumOrigin.Y)
	if extMinX != wantExtMinX || extMinY != wantExtMinY {
		t.Errorf("DXF $EXTMIN = (%s, %s), want (%s, %s)", extMinX, extMinY, wantExtMinX, wantExtMinY)
	}
}

func hasDXFPair(pairs []dxfPair, code, value string) bool {
	for _, p := range pairs {
		if p.code == code && p.value == value {
			return true
		}
	}
	return false
}

func findDXFHeaderValue(pairs []dxfPair, varName, valCode string) (string, bool) {
	for i := 0; i+1 < len(pairs); i++ {
		if pairs[i].code == "9" && pairs[i].value == varName && pairs[i+1].code == valCode {
			return pairs[i+1].value, true
		}
	}
	return "", false
}
