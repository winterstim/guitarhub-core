package render

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"strings"

	plans "github.com/winterstim/guitarhub-core/plans"
)

const (
	a4LandscapeWMM  = 297.0
	a4LandscapeHMM  = 210.0
	mmToPt          = 72.0 / 25.4
	pdfMarginMM     = 15.0
	pdfOverlapMM    = 15.0
	pdfBoundsPadMM  = 5.0
	pdfPrintableWMM = a4LandscapeWMM - 2*pdfMarginMM
	pdfPrintableHMM = a4LandscapeHMM - 2*pdfMarginMM
	pdfStepXMM      = pdfPrintableWMM - pdfOverlapMM
	pdfStepYMM      = pdfPrintableHMM - pdfOverlapMM
	bezierCircleK   = 0.5522847498
)

type tileGrid struct {
	startX float64
	startY float64
	cols   int
	rows   int
}

func computeTileGrid(b plans.Bounds) tileGrid {
	if !b.Valid() {
		return tileGrid{
			startX: 0,
			startY: 0,
			cols:   1,
			rows:   1,
		}
	}
	startX := b.MinX - pdfBoundsPadMM
	startY := b.MinY - pdfBoundsPadMM
	totalW := b.Width() + 2*pdfBoundsPadMM
	totalH := b.Height() + 2*pdfBoundsPadMM

	cols := 1
	if totalW > pdfPrintableWMM {
		cols = 1 + int(math.Ceil((totalW-pdfPrintableWMM)/pdfStepXMM))
	}
	rows := 1
	if totalH > pdfPrintableHMM {
		rows = 1 + int(math.Ceil((totalH-pdfPrintableHMM)/pdfStepYMM))
	}
	return tileGrid{
		startX: startX,
		startY: startY,
		cols:   cols,
		rows:   rows,
	}
}

type layerStyle struct {
	r, g, b   float64
	lineWidth float64
	dashed    bool
	dashPat   string
}

var layerStyles = map[string]layerStyle{
	plans.LayerOutline:          {r: 0.0, g: 0.0, b: 0.0, lineWidth: 0.85},
	plans.LayerNeckPocket:       {r: 0.10, g: 0.35, b: 0.75, lineWidth: 0.6},
	plans.LayerPickupRoutes:     {r: 0.75, g: 0.15, b: 0.15, lineWidth: 0.6},
	plans.LayerControlCavity:    {r: 0.15, g: 0.55, b: 0.25, lineWidth: 0.6},
	plans.LayerControlPlate:     {r: 0.31, g: 0.27, b: 0.90, lineWidth: 0.55, dashed: true, dashPat: "[2 2] 0 d"},
	plans.LayerSwitchCavity:     {r: 0.75, g: 0.10, b: 0.45, lineWidth: 0.6, dashed: true, dashPat: "[4 2] 0 d"},
	plans.LayerBridge:           {r: 0.55, g: 0.20, b: 0.65, lineWidth: 0.6},
	plans.LayerTremBlockRoute:   {r: 0.02, g: 0.47, b: 0.34, lineWidth: 0.65},
	plans.LayerTremSpringCavity: {r: 0.06, g: 0.46, b: 0.43, lineWidth: 0.6, dashed: true, dashPat: "[4 2] 0 d"},
	plans.LayerBackPlate:        {r: 0.20, g: 0.25, b: 0.33, lineWidth: 0.55, dashed: true, dashPat: "[2 2] 0 d"},
	plans.LayerStringFerrules:   {r: 0.71, g: 0.33, b: 0.04, lineWidth: 0.55},
	plans.LayerHoles:            {r: 0.80, g: 0.40, b: 0.05, lineWidth: 0.55},
	plans.LayerFretSlots:        {r: 0.05, g: 0.45, b: 0.55, lineWidth: 0.5},
	plans.LayerDatum:            {r: 0.01, g: 0.52, b: 0.78, lineWidth: 0.55},
	plans.LayerCenterline:       {r: 0.45, g: 0.45, b: 0.45, lineWidth: 0.45, dashed: true, dashPat: "[6 3 1.5 3] 0 d"},
	plans.LayerText:             {r: 0.15, g: 0.15, b: 0.15, lineWidth: 0.5},
}

func styleForLayer(name string) layerStyle {
	if style, ok := layerStyles[name]; ok {
		return style
	}
	return layerStyle{r: 0.25, g: 0.25, b: 0.25, lineWidth: 0.5}
}

type tileTransform struct {
	originX float64
	originY float64
}

func (t tileTransform) toX(xMM float64) float64 {
	return (pdfMarginMM + (xMM - t.originX)) * mmToPt
}

func (t tileTransform) toY(yMM float64) float64 {
	return (a4LandscapeHMM - pdfMarginMM - (yMM - t.originY)) * mmToPt
}

// WritePDF writes a 1:1 scale, tiled A4-landscape PDF 1.4 document of p to w
// containing a cover sheet and 4 separate tile sets: FRONT, BACK (MIRRORED),
// NECK / FRETBOARD, and CAVITIES. Output contains no timestamps or random
// identifiers and is byte-for-byte deterministic.
func WritePDF(w io.Writer, p plans.Plan) error {
	bodyBounds := p.BodyBounds
	if !bodyBounds.Valid() {
		bodyBounds = p.Bounds
	}

	frontLayers := buildPDFFrontLayers(p)
	frontGrid := computeTileGrid(padBounds(bodyBounds, 15.0))

	backLayers, backBounds := buildPDFBackLayers(p)
	if !backBounds.Valid() {
		backBounds = bodyBounds
	}
	backGrid := computeTileGrid(backBounds)

	neckLayers, neckBounds := buildPDFNeckFretboardLayers(p)
	neckGrid := computeTileGrid(neckBounds)

	cavityLayers := buildPDFCavitiesLayers(p)
	cavityGrid := computeTileGrid(bodyBounds)

	frontPages := frontGrid.rows * frontGrid.cols
	backPages := backGrid.rows * backGrid.cols
	neckPages := neckGrid.rows * neckGrid.cols
	cavityPages := cavityGrid.rows * cavityGrid.cols
	totalPages := 1 + frontPages + backPages + neckPages + cavityPages

	name := strings.TrimSpace(p.Spec.Name)
	if name == "" {
		name = "Custom Electric Guitar"
	}

	sheetIndex := []pdfSheetSetInfo{
		{label: "FRONT", desc: "Top body outline, pockets, pickups, bridge & holes", startPage: 2, count: frontPages, rows: frontGrid.rows, cols: frontGrid.cols},
		{label: "BACK (MIRRORED)", desc: "Mirrored outline, rear cavities, plates & through routes", startPage: 2 + frontPages, count: backPages, rows: backGrid.rows, cols: backGrid.cols},
		{label: "NECK / FRETBOARD", desc: "Fretboard outline, nut, fret slots & clipped centerline", startPage: 2 + frontPages + backPages, count: neckPages, rows: neckGrid.rows, cols: neckGrid.cols},
		{label: "CAVITIES", desc: "Body outline reference with all cavities, plates & holes", startPage: 2 + frontPages + backPages + neckPages, count: cavityPages, rows: cavityGrid.rows, cols: cavityGrid.cols},
	}

	streams := make([]string, 0, totalPages)
	streams = append(streams, renderCoverStream(name, p, sheetIndex, totalPages))

	pageNum := 2
	appendTiles := func(label string, layers []plans.Layer, g tileGrid) {
		for r := 0; r < g.rows; r++ {
			for c := 0; c < g.cols; c++ {
				streams = append(streams, renderTileStream(name, label, layers, g, r, c, pageNum, totalPages))
				pageNum++
			}
		}
	}
	appendTiles("FRONT", frontLayers, frontGrid)
	appendTiles("BACK (MIRRORED)", backLayers, backGrid)
	appendTiles("NECK / FRETBOARD", neckLayers, neckGrid)
	appendTiles("CAVITIES", cavityLayers, cavityGrid)

	// Object layout:
	//   1: /Catalog
	//   2: /Pages
	//   3: /Font (/Helvetica)
	//   4 + 2*i: /Page i
	//   5 + 2*i: /Contents stream i
	totalObjs := 3 + 2*totalPages
	offsets := make([]int, totalObjs+1)

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")

	// 1: Catalog
	offsets[1] = buf.Len()
	buf.WriteString("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")

	// 2: Pages
	offsets[2] = buf.Len()
	buf.WriteString("2 0 obj\n<< /Type /Pages /Kids [")
	for i := 0; i < totalPages; i++ {
		if i > 0 {
			buf.WriteByte(' ')
		}
		fmt.Fprintf(&buf, "%d 0 R", 4+2*i)
	}
	fmt.Fprintf(&buf, "] /Count %d >>\nendobj\n", totalPages)

	// 3: Font
	offsets[3] = buf.Len()
	buf.WriteString("3 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>\nendobj\n")

	mediaBoxW := FmtPT(a4LandscapeWMM * mmToPt)
	mediaBoxH := FmtPT(a4LandscapeHMM * mmToPt)

	for i, streamData := range streams {
		pageObjID := 4 + 2*i
		contentObjID := 5 + 2*i

		offsets[pageObjID] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [ 0 0 %s %s ] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>\nendobj\n",
			pageObjID, mediaBoxW, mediaBoxH, contentObjID)

		offsets[contentObjID] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n<< /Length %d >>\nstream\n%s\nendstream\nendobj\n",
			contentObjID, len(streamData), streamData)
	}

	xrefOffset := buf.Len()
	buf.WriteString("xref\n")
	fmt.Fprintf(&buf, "0 %d\n", totalObjs+1)
	buf.WriteString("0000000000 65535 f \n")
	for id := 1; id <= totalObjs; id++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[id])
	}

	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		totalObjs+1, xrefOffset)

	_, err := w.Write(buf.Bytes())
	return err
}

type pdfSheetSetInfo struct {
	label     string
	desc      string
	startPage int
	count     int
	rows      int
	cols      int
}

func padBounds(b plans.Bounds, padMM float64) plans.Bounds {
	if !b.Valid() {
		return b
	}
	return plans.Bounds{
		MinX: b.MinX - padMM,
		MinY: b.MinY - padMM,
		MaxX: b.MaxX + padMM,
		MaxY: b.MaxY + padMM,
	}
}

func buildPDFFrontLayers(p plans.Plan) []plans.Layer {
	allowed := map[string]bool{
		plans.LayerOutline:        true,
		plans.LayerNeckPocket:     true,
		plans.LayerPickupRoutes:   true,
		plans.LayerControlCavity:  true,
		plans.LayerSwitchCavity:   true,
		plans.LayerBridge:         true,
		plans.LayerTremBlockRoute: true,
		plans.LayerHoles:          true,
		plans.LayerDatum:          true,
		plans.LayerCenterline:     true,
		plans.LayerText:           true,
	}
	out := make([]plans.Layer, 0, len(allowed))
	for _, layer := range p.Layers {
		if !allowed[layer.Name] {
			continue
		}
		top := filterTopLayer(layer)
		if len(top.Routes) > 0 || len(top.Holes) > 0 || len(top.Lines) > 0 || len(top.Texts) > 0 {
			out = append(out, top)
		}
	}
	return out
}

func buildPDFBackLayers(p plans.Plan) ([]plans.Layer, plans.Bounds) {
	b := plans.Bounds{MinX: math.Inf(1), MinY: math.Inf(1), MaxX: math.Inf(-1), MaxY: math.Inf(-1)}
	for _, pt := range plans.MirrorPolygonY(p.BodyOutline) {
		b.Expand(pt)
	}

	out := make([]plans.Layer, 0, len(p.Layers))
	for _, layer := range p.Layers {
		if layer.Name == plans.LayerText {
			continue
		}
		backLayer := mirrorPDFLayer(layer, &b)
		if len(backLayer.Routes) > 0 || len(backLayer.Holes) > 0 || len(backLayer.Lines) > 0 {
			out = append(out, backLayer)
		}
	}

	return out, b
}

func mirrorPDFLayer(layer plans.Layer, b *plans.Bounds) plans.Layer {
	backLayer := plans.Layer{
		Name:    layer.Name,
		Face:    plans.FaceBack,
		DepthMM: layer.DepthMM,
	}
	isOutline := layer.Name == plans.LayerOutline
	isCenterline := layer.Name == plans.LayerCenterline

	for _, r := range layer.Routes {
		if !isOutline && !isBackVisible(r.Face, layer.Face, r.Through) {
			continue
		}
		mirrored := r
		mirrored.Points = plans.MirrorPolygonY(r.Points)
		for _, pt := range mirrored.Points {
			b.Expand(pt)
		}
		backLayer.Routes = append(backLayer.Routes, mirrored)
	}
	for _, h := range layer.Holes {
		if !isBackVisible(h.Face, layer.Face, h.Through) {
			continue
		}
		mirrored := h
		mirrored.Center = plans.MirrorPointY(h.Center)
		rad := h.DiameterMM / 2.0
		b.Expand(plans.Point{X: mirrored.Center.X - rad, Y: mirrored.Center.Y - rad})
		b.Expand(plans.Point{X: mirrored.Center.X + rad, Y: mirrored.Center.Y + rad})
		backLayer.Holes = append(backLayer.Holes, mirrored)
	}
	for _, ln := range layer.Lines {
		if !isCenterline && !isBackVisible(ln.Face, layer.Face, false) {
			continue
		}
		mirrored := ln
		mirrored.Start = plans.MirrorPointY(ln.Start)
		mirrored.End = plans.MirrorPointY(ln.End)
		if !isCenterline {
			b.Expand(mirrored.Start)
			b.Expand(mirrored.End)
		}
		backLayer.Lines = append(backLayer.Lines, mirrored)
	}

	return backLayer
}

func buildPDFNeckFretboardLayers(p plans.Plan) ([]plans.Layer, plans.Bounds) {
	fretBounds := plans.Bounds{MinX: math.Inf(1), MinY: math.Inf(1), MaxX: math.Inf(-1), MaxY: math.Inf(-1)}
	for _, pt := range p.Fretboard.Outline {
		fretBounds.Expand(pt)
	}

	var out []plans.Layer
	if fretLayer, ok := p.Layer(plans.LayerFretSlots); ok {
		for _, r := range fretLayer.Routes {
			for _, pt := range r.Points {
				fretBounds.Expand(pt)
			}
		}
		for _, ln := range fretLayer.Lines {
			fretBounds.Expand(ln.Start)
			fretBounds.Expand(ln.End)
		}
		if len(fretLayer.Routes) > 0 || len(fretLayer.Lines) > 0 || len(fretLayer.Holes) > 0 {
			out = append(out, *fretLayer)
		}
	}
	if !fretBounds.Valid() {
		fretBounds = p.Bounds
	}

	if clipped := clipFretCenterline(p, fretBounds); clipped != nil {
		out = append(out, *clipped)
	}

	return out, fretBounds
}

func clipFretCenterline(p plans.Plan, fretBounds plans.Bounds) *plans.Layer {
	if clLayer, ok := p.Layer(plans.LayerCenterline); ok && fretBounds.Valid() {
		clipped := plans.Layer{
			Name:    clLayer.Name,
			Face:    clLayer.Face,
			DepthMM: clLayer.DepthMM,
		}
		for _, ln := range clLayer.Lines {
			if seg, ok := clipLineToBounds(ln, fretBounds); ok {
				clipped.Lines = append(clipped.Lines, seg)
			}
		}
		if len(clipped.Lines) > 0 {
			return &clipped
		}
	}

	return nil
}

func buildPDFCavitiesLayers(p plans.Plan) []plans.Layer {
	allowed := map[string]bool{
		plans.LayerOutline:          true,
		plans.LayerNeckPocket:       true,
		plans.LayerPickupRoutes:     true,
		plans.LayerControlCavity:    true,
		plans.LayerControlPlate:     true,
		plans.LayerSwitchCavity:     true,
		plans.LayerTremBlockRoute:   true,
		plans.LayerTremSpringCavity: true,
		plans.LayerBackPlate:        true,
		plans.LayerStringFerrules:   true,
		plans.LayerHoles:            true,
	}
	out := make([]plans.Layer, 0, len(allowed))
	for _, layer := range p.Layers {
		if !allowed[layer.Name] {
			continue
		}
		if layer.Name == plans.LayerOutline {
			refLayer := plans.Layer{
				Name:    layer.Name,
				Face:    layer.Face,
				DepthMM: layer.DepthMM,
				Routes:  make([]plans.Route, len(layer.Routes)),
			}
			for i, r := range layer.Routes {
				r.Operation = "reference"
				refLayer.Routes[i] = r
			}
			if len(refLayer.Routes) > 0 {
				out = append(out, refLayer)
			}
			continue
		}
		if len(layer.Routes) > 0 || len(layer.Holes) > 0 || len(layer.Lines) > 0 {
			out = append(out, layer)
		}
	}
	return out
}

func clipLineToBounds(ln plans.Line, b plans.Bounds) (plans.Line, bool) {
	dx := ln.End.X - ln.Start.X
	dy := ln.End.Y - ln.Start.Y
	t0, t1 := 0.0, 1.0
	clipTest := func(p, q float64) bool {
		if p == 0 {
			return q >= 0
		}
		r := q / p
		if p < 0 {
			if r > t1 {
				return false
			}
			if r > t0 {
				t0 = r
			}
			return true
		}
		if r < t0 {
			return false
		}
		if r < t1 {
			t1 = r
		}
		return true
	}
	if !clipTest(-dx, ln.Start.X-b.MinX) ||
		!clipTest(dx, b.MaxX-ln.Start.X) ||
		!clipTest(-dy, ln.Start.Y-b.MinY) ||
		!clipTest(dy, b.MaxY-ln.Start.Y) {
		return plans.Line{}, false
	}
	out := ln
	out.Start = plans.Point{X: ln.Start.X + t0*dx, Y: ln.Start.Y + t0*dy}
	out.End = plans.Point{X: ln.Start.X + t1*dx, Y: ln.Start.Y + t1*dy}
	return out, true
}

func renderCoverStream(name string, p plans.Plan, sheetIndex []pdfSheetSetInfo, totalPages int) string {
	var sb strings.Builder

	leftPt := pdfMarginMM * mmToPt
	bottomPt := pdfMarginMM * mmToPt
	printWPt := pdfPrintableWMM * mmToPt
	printHPt := pdfPrintableHMM * mmToPt

	// Outer page frame.
	sb.WriteString("q\n0.650 0.650 0.650 RG 0.600 w [] 0 d\n")
	fmt.Fprintf(&sb, "%s %s %s %s re S\n",
		FmtPT(leftPt), FmtPT(bottomPt), FmtPT(printWPt), FmtPT(printHPt))
	sb.WriteString("Q\n")

	drawText := func(xMM, yMM, fontPt float64, text string) {
		fmt.Fprintf(&sb, "BT /F1 %s Tf %s %s Td (%s) Tj ET\n",
			FmtNum(fontPt, 1), FmtPT(xMM*mmToPt), FmtPT(yMM*mmToPt), pdfEscapeString(text))
	}
	drawBox := func(yMM, hMM float64) {
		const xMM, wMM = 20, 257
		fmt.Fprintf(&sb, "%s %s %s %s re S\n",
			FmtPT(xMM*mmToPt), FmtPT(yMM*mmToPt), FmtPT(wMM*mmToPt), FmtPT(hMM*mmToPt))
	}

	// Title.
	sb.WriteString("q\n0.080 0.080 0.080 rg\n")
	drawText(20, 186, 15, fmt.Sprintf("%s \u2014 Production Build Plan", name))
	sb.WriteString("Q\n")

	// Prominent scaling notice banner.
	sb.WriteString("q\n0.970 0.920 0.920 rg 0.720 0.120 0.120 RG 0.800 w [] 0 d\n")
	fmt.Fprintf(&sb, "%s %s %s %s re B\n",
		FmtPT(20*mmToPt), FmtPT(174*mmToPt), FmtPT(257*mmToPt), FmtPT(8*mmToPt))
	sb.WriteString("0.680 0.080 0.080 rg\n")
	drawText(24, 176.5, 10, "PRINT AT 100% - DISABLE FIT TO PAGE  |  VERIFY 1:1 CALIBRATION TARGETS BEFORE CUTTING")
	sb.WriteString("Q\n")

	// Concise spec summary box.
	styleDesc := nonEmptyOr(p.Spec.Style, nonEmptyOr(p.Spec.Body.Shape, "custom"))
	if s := strings.TrimSpace(p.Spec.Body.Shape); s != "" && !strings.EqualFold(s, styleDesc) {
		styleDesc = fmt.Sprintf("%s (%s)", styleDesc, s)
	}
	bodyWood := nonEmptyOr(p.Spec.Body.Wood, "(unspecified)")
	thickness := FmtMM(p.Spec.Body.ThicknessMM) + " mm"
	scaleDesc := FmtMM(p.Spec.Neck.Scale.CenterScaleMM()) + " mm"
	if p.Spec.Neck.Scale.IsMultiscale() {
		scaleDesc = fmt.Sprintf("%s / %s mm (P%s)",
			FmtMM(p.Spec.Neck.Scale.EffectiveBassMM()),
			FmtMM(p.Spec.Neck.Scale.EffectiveTrebleMM()),
			FmtNum(p.Spec.Neck.Scale.PerpendicularFret, 1))
	}
	handedness := nonEmptyOr(p.Spec.Handedness, "right")
	bridge := nonEmptyOr(p.Spec.Bridge.Type, "(unspecified)")
	ctrlAccess := nonEmptyOr(p.Spec.ControlCavity.Access, nonEmptyOr(p.Spec.ControlCavity.Side, "rear"))
	if strings.EqualFold(ctrlAccess, "top") {
		ctrlAccess = "front"
	}

	sb.WriteString("q\n0.700 0.700 0.700 RG 0.500 w [] 0 d\n")
	drawBox(151, 20)
	sb.WriteString("0.100 0.100 0.100 rg\n")
	drawText(23, 166.5, 8.5, "SPECIFICATION SUMMARY")
	drawText(23, 161.5, 8, fmt.Sprintf("Style: %s", styleDesc))
	drawText(105, 161.5, 8, fmt.Sprintf("Body Wood: %s", bodyWood))
	drawText(195, 161.5, 8, fmt.Sprintf("Thickness: %s", thickness))
	drawText(23, 157, 8, fmt.Sprintf("Scale: %s", scaleDesc))
	drawText(105, 157, 8, fmt.Sprintf("Frets: %d (%d-string)", p.Spec.Neck.FretCount, p.Spec.Strings))
	drawText(195, 157, 8, fmt.Sprintf("Handedness: %s", handedness))
	drawText(23, 152.5, 8, fmt.Sprintf("Bridge: %s", bridge))
	drawText(105, 152.5, 8, fmt.Sprintf("Control Access: %s", ctrlAccess))
	sb.WriteString("Q\n")

	// Sheet Index box.
	sb.WriteString("q\n0.700 0.700 0.700 RG 0.500 w [] 0 d\n")
	drawBox(119, 29)
	sb.WriteString("0.100 0.100 0.100 rg\n")
	drawText(23, 143.5, 8.5, fmt.Sprintf("SHEET INDEX (Page 1 Cover | %d Pages Total)", totalPages))
	for i, s := range sheetIndex {
		rowY := 138.5 - float64(i)*5.0
		rangeText := fmt.Sprintf("Page %d (1 tile)", s.startPage)
		if s.count > 1 {
			rangeText = fmt.Sprintf("Pages %d-%d (%d tiles, %dx%d)", s.startPage, s.startPage+s.count-1, s.count, s.rows, s.cols)
		}
		drawText(23, rowY, 8, fmt.Sprintf("%d. %s", i+1, s.label))
		drawText(76, rowY, 8, s.desc)
		drawText(208, rowY, 8, rangeText)
	}
	sb.WriteString("Q\n")

	// Calibration Targets side-by-side: 100 mm check bar & 50 mm x 50 mm calibration square.
	sb.WriteString("q\n0.700 0.700 0.700 RG 0.500 w [] 0 d\n")
	drawBox(58, 58)
	sb.WriteString("0.100 0.100 0.100 rg\n")
	drawText(23, 112, 8.5, "1:1 SCALE CALIBRATION TARGETS (VERIFY WITH STEEL RULE BEFORE CUTTING)")
	sb.WriteString("Q\n")

	drawCheckBar(&sb, 26*mmToPt, 84*mmToPt)
	sb.WriteString("q\n0.150 0.150 0.150 rg\n")
	drawText(26, 76, 7.5, "100.0 mm end-to-end (283.4646 pt)")
	sb.WriteString("Q\n")

	drawCalibrationSquare(&sb, 155*mmToPt, 60*mmToPt)

	// Warnings block.
	sb.WriteString("q\n0.700 0.700 0.700 RG 0.500 w [] 0 d\n")
	drawBox(18, 38)
	sb.WriteString("0.100 0.100 0.100 rg\n")
	if len(p.Warnings) == 0 {
		drawText(23, 51.5, 8.5, "WARNINGS: None")
	} else {
		drawText(23, 51.5, 8.5, "WARNINGS:")
		warnLines := formatPDFWarningLines(p.Warnings, 105, 10)
		for i, line := range warnLines {
			drawText(23, 47.0-float64(i)*2.9, 7.5, line)
		}
	}
	sb.WriteString("Q\n")

	return strings.TrimRight(sb.String(), "\n")
}

func formatPDFWarningLines(warnings []plans.Warning, maxChars, maxLines int) []string {
	grouped := deduplicateWarnings(warnings)
	if len(grouped) == 0 || maxLines <= 0 {
		return nil
	}
	var out []string
	for i, g := range grouped {
		msg := strings.TrimSpace(g.warning.Msg)
		countSuffix := ""
		if g.count > 1 {
			countSuffix = fmt.Sprintf(" (%dx)", g.count)
		}
		entry := fmt.Sprintf("- [%s]%s %s", g.warning.Code, countSuffix, msg)
		wrapped := wrapWords(entry, maxChars)
		if len(wrapped) == 0 {
			continue
		}
		for j := 1; j < len(wrapped); j++ {
			wrapped[j] = "  " + wrapped[j]
		}
		if len(out)+len(wrapped) > maxLines {
			return appendTruncatedWarnings(out, wrapped, len(grouped)-i, len(grouped), maxLines)
		}
		out = append(out, wrapped...)
	}
	return out
}

func appendTruncatedWarnings(out, wrapped []string, remaining, total, maxLines int) []string {
	if len(out) == 0 {
		keep := max(0, min(maxLines-1, len(wrapped)))
		out = append(out, wrapped[:keep]...)
		return append(out, fmt.Sprintf("... (%d warning(s) total; see BOM for full text)", total))
	}
	if len(out) >= maxLines {
		out = out[:maxLines-1]
		remaining++
	}
	return append(out, fmt.Sprintf("... and %d more warning(s) (see BOM)", remaining))
}

func wrapWords(text string, maxChars int) []string {
	if maxChars <= 0 {
		return []string{text}
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	lines := make([]string, 0, 1)
	cur := words[0]
	for _, w := range words[1:] {
		if len(cur)+1+len(w) <= maxChars {
			cur += " " + w
		} else {
			lines = append(lines, cur)
			cur = w
		}
	}
	lines = append(lines, cur)
	return lines
}

func drawCalibrationSquare(sb *strings.Builder, originXPt, originYPt float64) {
	sqSizePt := FmtPT(50.0 * mmToPt) // 141.7323 pt
	halfPt := FmtPT(25.0 * mmToPt)
	tickPt := FmtPT(2.0 * mmToPt)
	farTickStartPt := FmtPT(48.0 * mmToPt)

	sb.WriteString("q\n")
	sb.WriteString("0.000 0.000 0.000 RG 0.000 0.000 0.000 rg 0.600 w [] 0 d\n")
	fmt.Fprintf(sb, "1 0 0 1 %s %s cm\n", FmtPT(originXPt), FmtPT(originYPt))
	fmt.Fprintf(sb, "0 0 %s %s re S\n", sqSizePt, sqSizePt)
	// Midpoint edge ticks.
	fmt.Fprintf(sb, "%s 0 m %s %s l S\n", halfPt, halfPt, tickPt)
	fmt.Fprintf(sb, "%s %s m %s %s l S\n", halfPt, sqSizePt, halfPt, farTickStartPt)
	fmt.Fprintf(sb, "0 %s m %s %s l S\n", halfPt, tickPt, halfPt)
	fmt.Fprintf(sb, "%s %s m %s %s l S\n", sqSizePt, halfPt, farTickStartPt, halfPt)
	fmt.Fprintf(sb, "BT /F1 7 Tf %s %s Td (50 mm CALIBRATION SQUARE) Tj ET\n",
		FmtPT(4.0*mmToPt), FmtPT(26.5*mmToPt))
	fmt.Fprintf(sb, "BT /F1 7 Tf %s %s Td (50.0 x 50.0 mm) Tj ET\n",
		FmtPT(13.0*mmToPt), FmtPT(21.5*mmToPt))
	fmt.Fprintf(sb, "BT /F1 6.5 Tf %s %s Td (141.7323 x 141.7323 pt) Tj ET\n",
		FmtPT(9.5*mmToPt), FmtPT(17.0*mmToPt))
	sb.WriteString("Q\n")
}

func renderTileStream(name, viewLabel string, layers []plans.Layer, g tileGrid, row, col, pageNum, totalPages int) string {
	var sb strings.Builder

	tx := tileTransform{
		originX: g.startX + float64(col)*pdfStepXMM,
		originY: g.startY + float64(row)*pdfStepYMM,
	}

	leftPt := pdfMarginMM * mmToPt
	bottomPt := pdfMarginMM * mmToPt
	printWPt := pdfPrintableWMM * mmToPt
	printHPt := pdfPrintableHMM * mmToPt
	rightPt := (pdfMarginMM + pdfPrintableWMM) * mmToPt
	topPt := (pdfMarginMM + pdfPrintableHMM) * mmToPt

	// 1. Clipped 1:1 plan geometry.
	sb.WriteString("q\n")
	fmt.Fprintf(&sb, "%s %s %s %s re W n\n",
		FmtPT(leftPt), FmtPT(bottomPt), FmtPT(printWPt), FmtPT(printHPt))
	sb.WriteString("1 J 1 j\n")

	for _, layer := range layers {
		style := styleForLayer(layer.Name)
		fmt.Fprintf(&sb, "%s %s %s RG %s %s %s rg %s w\n",
			FmtNum(style.r, 3), FmtNum(style.g, 3), FmtNum(style.b, 3),
			FmtNum(style.r, 3), FmtNum(style.g, 3), FmtNum(style.b, 3),
			FmtNum(style.lineWidth, 3))
		if style.dashed {
			sb.WriteString(style.dashPat + "\n")
		} else {
			sb.WriteString("[] 0 d\n")
		}

		for _, route := range layer.Routes {
			drawPDFRoute(&sb, tx, route, style)
		}
		for _, ln := range layer.Lines {
			drawPDFLine(&sb, tx, ln)
		}
		for _, h := range layer.Holes {
			drawPDFHole(&sb, tx, h)
		}
		for _, txt := range layer.Texts {
			drawPDFText(&sb, tx, txt)
		}
	}
	sb.WriteString("Q\n")

	// 2. Printable boundary frame & overlap dashed lines.
	sb.WriteString("q\n")
	sb.WriteString("0.700 0.700 0.700 RG 0.400 w [] 0 d\n")
	fmt.Fprintf(&sb, "%s %s %s %s re S\n",
		FmtPT(leftPt), FmtPT(bottomPt), FmtPT(printWPt), FmtPT(printHPt))

	overlapRightX := (pdfMarginMM + pdfStepXMM) * mmToPt
	overlapBottomY := (pdfMarginMM + pdfOverlapMM) * mmToPt
	sb.WriteString("0.400 0.400 0.400 RG 0.500 w [3 3] 0 d\n")
	fmt.Fprintf(&sb, "%s %s m %s %s l S\n",
		FmtPT(overlapRightX), FmtPT(bottomPt), FmtPT(overlapRightX), FmtPT(topPt))
	fmt.Fprintf(&sb, "%s %s m %s %s l S\n",
		FmtPT(leftPt), FmtPT(overlapBottomY), FmtPT(rightPt), FmtPT(overlapBottomY))
	sb.WriteString("[] 0 d\n")

	// 3. Registration crosshairs (+ inside 3 mm circle) at printable/overlap corners.
	sb.WriteString("0.150 0.150 0.150 RG 0.450 w\n")
	corners := [][2]float64{
		{leftPt, topPt},
		{rightPt, topPt},
		{leftPt, bottomPt},
		{rightPt, bottomPt},
		{overlapRightX, topPt},
		{overlapRightX, bottomPt},
		{leftPt, overlapBottomY},
		{rightPt, overlapBottomY},
		{overlapRightX, overlapBottomY},
	}
	for _, pt := range corners {
		drawRegistrationCrosshair(&sb, pt[0], pt[1])
	}
	sb.WriteString("Q\n")

	// 4. Tile header in top margin.
	header := fmt.Sprintf("%s \u2014 %s Tile R%dC%d (Page %d of %d) | 1:1 Scale (mm) | PRINT AT 100%% - DISABLE FIT TO PAGE",
		name, viewLabel, row+1, col+1, pageNum, totalPages)
	headerY := (a4LandscapeHMM - 9.5) * mmToPt
	sb.WriteString("q\n0.100 0.100 0.100 rg\n")
	fmt.Fprintf(&sb, "BT /F1 8.5 Tf %s %s Td (%s) Tj ET\n",
		FmtPT(leftPt), FmtPT(headerY), pdfEscapeString(header))
	sb.WriteString("Q\n")

	// 5. 100 mm calibration check bar in bottom-left margin area.
	drawCheckBar(&sb, leftPt, 5.0*mmToPt)

	return strings.TrimRight(sb.String(), "\n")
}

func drawPDFRoute(sb *strings.Builder, tx tileTransform, r plans.Route, baseStyle layerStyle) {
	if len(r.Points) < 2 {
		return
	}
	needDashReset := false
	if !baseStyle.dashed && (r.Operation == "reference" || r.Operation == "profile-offset") {
		sb.WriteString("[3 2] 0 d\n")
		needDashReset = true
	}

	fmt.Fprintf(sb, "%s %s m\n", FmtPT(tx.toX(r.Points[0].X)), FmtPT(tx.toY(r.Points[0].Y)))
	for i := 1; i < len(r.Points); i++ {
		fmt.Fprintf(sb, "%s %s l\n", FmtPT(tx.toX(r.Points[i].X)), FmtPT(tx.toY(r.Points[i].Y)))
	}
	if r.Closed {
		sb.WriteString("h S\n")
	} else {
		sb.WriteString("S\n")
	}

	if needDashReset {
		sb.WriteString("[] 0 d\n")
	}
}

func drawPDFLine(sb *strings.Builder, tx tileTransform, ln plans.Line) {
	fmt.Fprintf(sb, "%s %s m %s %s l S\n",
		FmtPT(tx.toX(ln.Start.X)), FmtPT(tx.toY(ln.Start.Y)),
		FmtPT(tx.toX(ln.End.X)), FmtPT(tx.toY(ln.End.Y)))
}

func drawPDFHole(sb *strings.Builder, tx tileTransform, h plans.Hole) {
	rad := (h.DiameterMM / 2.0) * mmToPt
	if rad <= 0 {
		return
	}
	cx := tx.toX(h.Center.X)
	cy := tx.toY(h.Center.Y)
	drawBezierCircle(sb, cx, cy, rad)
	// Small center mark for drilling alignment.
	mark := math.Min(rad*0.45, 1.5*mmToPt)
	fmt.Fprintf(sb, "%s %s m %s %s l %s %s m %s %s l S\n",
		FmtPT(cx-mark), FmtPT(cy), FmtPT(cx+mark), FmtPT(cy),
		FmtPT(cx), FmtPT(cy-mark), FmtPT(cx), FmtPT(cy+mark))
}

func drawBezierCircle(sb *strings.Builder, cx, cy, rad float64) {
	c := rad * bezierCircleK
	fmt.Fprintf(sb, "%s %s m\n", FmtPT(cx+rad), FmtPT(cy))
	fmt.Fprintf(sb, "%s %s %s %s %s %s c\n",
		FmtPT(cx+rad), FmtPT(cy+c), FmtPT(cx+c), FmtPT(cy+rad), FmtPT(cx), FmtPT(cy+rad))
	fmt.Fprintf(sb, "%s %s %s %s %s %s c\n",
		FmtPT(cx-c), FmtPT(cy+rad), FmtPT(cx-rad), FmtPT(cy+c), FmtPT(cx-rad), FmtPT(cy))
	fmt.Fprintf(sb, "%s %s %s %s %s %s c\n",
		FmtPT(cx-rad), FmtPT(cy-c), FmtPT(cx-c), FmtPT(cy-rad), FmtPT(cx), FmtPT(cy-rad))
	fmt.Fprintf(sb, "%s %s %s %s %s %s c\n",
		FmtPT(cx+c), FmtPT(cy-rad), FmtPT(cx+rad), FmtPT(cy-c), FmtPT(cx+rad), FmtPT(cy))
	sb.WriteString("h S\n")
}

func drawPDFText(sb *strings.Builder, tx tileTransform, txt plans.TextItem) {
	if txt.Text == "" {
		return
	}
	fontPt := txt.HeightMM * mmToPt
	if fontPt <= 0 {
		fontPt = 8.0
	}
	x := tx.toX(txt.Pos.X)
	y := tx.toY(txt.Pos.Y)
	approxW := 0.52 * fontPt * float64(len([]rune(txt.Text)))
	switch txt.Anchor {
	case "middle":
		x -= approxW / 2.0
	case "end":
		x -= approxW
	}
	fmt.Fprintf(sb, "BT /F1 %s Tf %s %s Td (%s) Tj ET\n",
		FmtPT(fontPt), FmtPT(x), FmtPT(y), pdfEscapeString(txt.Text))
}

func drawRegistrationCrosshair(sb *strings.Builder, cx, cy float64) {
	rad := 1.5 * mmToPt // 3 mm diameter circle
	arm := 2.5 * mmToPt
	drawBezierCircle(sb, cx, cy, rad)
	fmt.Fprintf(sb, "%s %s m %s %s l %s %s m %s %s l S\n",
		FmtPT(cx-arm), FmtPT(cy), FmtPT(cx+arm), FmtPT(cy),
		FmtPT(cx), FmtPT(cy-arm), FmtPT(cx), FmtPT(cy+arm))
}

func drawCheckBar(sb *strings.Builder, originXPt, originYPt float64) {
	barLenPt := FmtPT(100.0 * mmToPt) // 283.4646 pt
	tallTickPt := FmtPT(3.2 * mmToPt)
	shortTickPt := FmtPT(1.8 * mmToPt)
	labelYPt := FmtPT(4.2 * mmToPt)

	sb.WriteString("q\n")
	sb.WriteString("0.000 0.000 0.000 RG 0.000 0.000 0.000 rg 0.600 w [] 0 d\n")
	fmt.Fprintf(sb, "1 0 0 1 %s %s cm\n", FmtPT(originXPt), FmtPT(originYPt))
	fmt.Fprintf(sb, "0 0 m %s 0 l S\n", barLenPt)
	for i := 0; i <= 20; i++ {
		tickX := FmtPT(float64(i) * 5.0 * mmToPt)
		tickH := shortTickPt
		if i%2 == 0 {
			tickH = tallTickPt
		}
		fmt.Fprintf(sb, "%s 0 m %s %s l S\n", tickX, tickX, tickH)
	}
	fmt.Fprintf(sb, "BT /F1 7 Tf 0 %s Td (100 mm CHECK BAR - VERIFY 1:1 SCALE) Tj ET\n", labelYPt)
	sb.WriteString("Q\n")
}

// pdfEscapeString converts a UTF-8 string into a PDF WinAnsiEncoding literal
// string body, escaping '(', ')', '\', and non-ASCII bytes.
func pdfEscapeString(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for _, r := range s {
		var b byte
		switch {
		case r >= 0x20 && r <= 0x7E:
			b = byte(r)
		case r == '\u2014': // em-dash
			b = 0x97
		case r == '\u2013': // en-dash
			b = 0x96
		case r >= 0xA0 && r <= 0xFF:
			b = byte(r)
		default:
			b = '?'
		}
		switch b {
		case '(', ')', '\\':
			sb.WriteByte('\\')
			sb.WriteByte(b)
		default:
			if b >= 0x20 && b <= 0x7E {
				sb.WriteByte(b)
			} else {
				fmt.Fprintf(&sb, "\\%03o", b)
			}
		}
	}
	return sb.String()
}
