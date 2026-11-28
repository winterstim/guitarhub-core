package render

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strings"

	plans "github.com/winterstim/guitarhub-core/plans"
)

const (
	svgMarginMM  = 20.0
	svgViewGapMM = 40.0
)

// WriteSVG renders p at true 1:1 millimetre scale as a deterministic SVG document
// containing stacked TOP and mirrored BACK views, with TOP coordinates shifted
// so p.DatumOrigin sits at (0, 0).
func WriteSVG(w io.Writer, p plans.Plan) error {
	dx, dy := p.DatumOrigin.X, p.DatumOrigin.Y
	viewBounds := p.Bounds
	if viewBounds.Valid() {
		viewBounds = shiftBounds(viewBounds, -dx, -dy)
	}
	var backLayers []plans.Layer
	if p.Bounds.Valid() && (p.Bounds.Width() > 0 || p.Bounds.Height() > 0) {
		var backBounds plans.Bounds
		backLayers, backBounds = buildSVGBackLayers(p)
		if backBounds.Valid() {
			viewBounds.Merge(backBounds)
		}
	}

	minX, minY, width, height := svgViewport(viewBounds)

	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	fmt.Fprintf(&buf, `<svg xmlns="http://www.w3.org/2000/svg" width="%smm" height="%smm" viewBox="%s %s %s %s">`+"\n",
		FmtMM(width),
		FmtMM(height),
		FmtMM(minX),
		FmtMM(minY),
		FmtMM(width),
		FmtMM(height),
	)

	buf.WriteString("  <title>")
	writeEscapedXML(&buf, p.Spec.Name)
	buf.WriteString("</title>\n")

	buf.WriteString(`  <style>
    polygon, polyline, circle, line { fill: none; stroke-linecap: round; stroke-linejoin: round; }
    .layer-OUTLINE { stroke: #111827; stroke-width: 0.5; }
    .layer-NECK_POCKET { stroke: #1d4ed8; stroke-width: 0.35; }
    .layer-PICKUP_ROUTES { stroke: #dc2626; stroke-width: 0.35; }
    .layer-CONTROL_CAVITY { stroke: #7c3aed; stroke-width: 0.35; stroke-dasharray: 4 2; }
    .layer-CONTROL_PLATE { stroke: #4f46e5; stroke-width: 0.3; stroke-dasharray: 2 2; }
    .layer-SWITCH_CAVITY { stroke: #be185d; stroke-width: 0.35; stroke-dasharray: 4 2; }
    .layer-BRIDGE { stroke: #059669; stroke-width: 0.35; }
    .layer-TREM_BLOCK_ROUTE { stroke: #047857; stroke-width: 0.4; }
    .layer-TREM_SPRING_CAVITY { stroke: #0f766e; stroke-width: 0.35; stroke-dasharray: 4 2; }
    .layer-BACK_PLATE { stroke: #334155; stroke-width: 0.3; stroke-dasharray: 2 2; }
    .layer-STRING_FERRULE { stroke: #b45309; stroke-width: 0.3; }
    .layer-HOLES { stroke: #d97706; stroke-width: 0.3; }
    .layer-FRET_SLOTS { stroke: #0891b2; stroke-width: 0.25; }
    .layer-DATUM { stroke: #0284c7; stroke-width: 0.35; }
    .layer-CENTERLINE { stroke: #6b7280; stroke-width: 0.2; stroke-dasharray: 8 2 2 2; }
    .layer-TEXT { fill: #111827; stroke: none; font-family: sans-serif; }
  </style>` + "\n")

	buf.WriteString(`  <g id="TOP">` + "\n")
	for _, layer := range p.Layers {
		topLayer := shiftLayer(filterTopLayer(layer), -dx, -dy)
		writeSVGLayer(&buf, topLayer.Name, topLayer)
	}
	buf.WriteString("  </g>\n")

	if len(backLayers) > 0 {
		buf.WriteString(`  <g id="BACK">` + "\n")
		for _, layer := range backLayers {
			writeSVGLayer(&buf, "BACK-"+layer.Name, layer)
		}
		buf.WriteString("  </g>\n")
	}

	buf.WriteString("</svg>\n")

	_, err := w.Write(buf.Bytes())
	return err
}

func writeSVGLayer(buf *bytes.Buffer, groupID string, layer plans.Layer) {
	escapedID := escapeXML(groupID)
	escapedClass := escapeXML(layer.Name)
	fmt.Fprintf(buf, `    <g id="%s" class="layer-%s">`+"\n", escapedID, escapedClass)

	for _, r := range layer.Routes {
		writeSVGRoute(buf, r)
	}
	for _, h := range layer.Holes {
		writeSVGHole(buf, h)
	}
	for _, ln := range layer.Lines {
		writeSVGLine(buf, ln)
	}
	for _, txt := range layer.Texts {
		writeSVGText(buf, txt)
	}

	buf.WriteString("    </g>\n")
}

func filterTopLayer(layer plans.Layer) plans.Layer {
	out := plans.Layer{
		Name:    layer.Name,
		Face:    layer.Face,
		DepthMM: layer.DepthMM,
	}
	for _, r := range layer.Routes {
		if isTopVisible(r.Face, layer.Face, r.Through) {
			out.Routes = append(out.Routes, r)
		}
	}
	for _, h := range layer.Holes {
		if isTopVisible(h.Face, layer.Face, h.Through) {
			out.Holes = append(out.Holes, h)
		}
	}
	for _, ln := range layer.Lines {
		if isTopVisible(ln.Face, layer.Face, false) {
			out.Lines = append(out.Lines, ln)
		}
	}
	if !strings.EqualFold(strings.TrimSpace(layer.Face), plans.FaceBack) {
		out.Texts = layer.Texts
	}
	return out
}

func shiftBounds(b plans.Bounds, dx, dy float64) plans.Bounds {
	if !b.Valid() {
		return b
	}
	return plans.Bounds{
		MinX: b.MinX + dx,
		MinY: b.MinY + dy,
		MaxX: b.MaxX + dx,
		MaxY: b.MaxY + dy,
	}
}

func shiftLayer(layer plans.Layer, dx, dy float64) plans.Layer {
	if dx == 0 && dy == 0 {
		return layer
	}
	out := plans.Layer{
		Name:    layer.Name,
		Face:    layer.Face,
		DepthMM: layer.DepthMM,
	}
	if len(layer.Routes) > 0 {
		out.Routes = make([]plans.Route, len(layer.Routes))
		for i, r := range layer.Routes {
			r.Points = plans.TranslatePolygon(r.Points, dx, dy)
			out.Routes[i] = r
		}
	}
	if len(layer.Holes) > 0 {
		out.Holes = make([]plans.Hole, len(layer.Holes))
		for i, h := range layer.Holes {
			h.Center = plans.Point{X: h.Center.X + dx, Y: h.Center.Y + dy}
			out.Holes[i] = h
		}
	}
	if len(layer.Lines) > 0 {
		out.Lines = make([]plans.Line, len(layer.Lines))
		for i, ln := range layer.Lines {
			ln.Start = plans.Point{X: ln.Start.X + dx, Y: ln.Start.Y + dy}
			ln.End = plans.Point{X: ln.End.X + dx, Y: ln.End.Y + dy}
			out.Lines[i] = ln
		}
	}
	if len(layer.Texts) > 0 {
		out.Texts = make([]plans.TextItem, len(layer.Texts))
		for i, t := range layer.Texts {
			t.Pos = plans.Point{X: t.Pos.X + dx, Y: t.Pos.Y + dy}
			out.Texts[i] = t
		}
	}
	return out
}

func buildSVGBackLayers(p plans.Plan) ([]plans.Layer, plans.Bounds) {
	bodyB := p.BodyBounds
	if !bodyB.Valid() {
		bodyB = p.Bounds
	}
	dx, dy := p.DatumOrigin.X, p.DatumOrigin.Y
	topMaxY := p.Bounds.MaxY - dy
	backOffsetY := topMaxY + svgViewGapMM + bodyB.MaxY
	mirrorPt := func(pt plans.Point) plans.Point {
		return plans.Point{X: pt.X - dx, Y: backOffsetY - pt.Y}
	}

	b := plans.Bounds{MinX: math.Inf(1), MinY: math.Inf(1), MaxX: math.Inf(-1), MaxY: math.Inf(-1)}

	headerLayer := plans.Layer{
		Name: plans.LayerText,
		Face: plans.FaceBack,
		Texts: []plans.TextItem{
			{
				Text:     "BACK VIEW (MIRRORED)",
				Pos:      plans.Point{X: bodyB.MinX - dx, Y: topMaxY + svgViewGapMM - 6.0},
				HeightMM: 5.0,
				Anchor:   "start",
			},
		},
	}
	b.Expand(headerLayer.Texts[0].Pos)

	layers := make([]plans.Layer, 0, len(p.Layers)+1)
	layers = append(layers, headerLayer)

	for _, layer := range p.Layers {
		if layer.Name == plans.LayerText {
			continue
		}
		backLayer := mirrorSVGLayer(layer, &b, mirrorPt)
		if len(backLayer.Routes) > 0 || len(backLayer.Holes) > 0 || len(backLayer.Lines) > 0 {
			layers = append(layers, backLayer)
		}
	}

	return layers, b
}

func mirrorSVGLayer(layer plans.Layer, b *plans.Bounds, mirrorPt func(plans.Point) plans.Point) plans.Layer {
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
		mirrored.Points = make([]plans.Point, len(r.Points))
		for i, pt := range r.Points {
			mpt := mirrorPt(pt)
			mirrored.Points[i] = mpt
			b.Expand(mpt)
		}
		backLayer.Routes = append(backLayer.Routes, mirrored)
	}
	for _, h := range layer.Holes {
		if !isBackVisible(h.Face, layer.Face, h.Through) {
			continue
		}
		mirrored := h
		mirrored.Center = mirrorPt(h.Center)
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
		mirrored.Start = mirrorPt(ln.Start)
		mirrored.End = mirrorPt(ln.End)
		b.Expand(mirrored.Start)
		b.Expand(mirrored.End)
		backLayer.Lines = append(backLayer.Lines, mirrored)
	}

	return backLayer
}

func svgViewport(b plans.Bounds) (minX, minY, width, height float64) {
	if !b.Valid() {
		return -svgMarginMM, -svgMarginMM, 2 * svgMarginMM, 2 * svgMarginMM
	}
	minX = b.MinX - svgMarginMM
	minY = b.MinY - svgMarginMM
	width = b.Width() + 2*svgMarginMM
	height = b.Height() + 2*svgMarginMM
	if width <= 0 {
		width = 2 * svgMarginMM
	}
	if height <= 0 {
		height = 2 * svgMarginMM
	}
	return minX, minY, width, height
}

func writeSVGRoute(buf *bytes.Buffer, r plans.Route) {
	tag := "polyline"
	if r.Closed {
		tag = "polygon"
	}
	pts := make([]string, len(r.Points))
	for i, pt := range r.Points {
		pts[i] = FmtMM(pt.X) + "," + FmtMM(pt.Y)
	}
	fmt.Fprintf(buf, `    <%s points="%s" data-name="%s" data-depth-mm="%s" data-operation="%s"`,
		tag,
		strings.Join(pts, " "),
		escapeXML(r.Name),
		FmtMM(r.DepthMM),
		escapeXML(r.Operation),
	)
	if r.Through {
		buf.WriteString(` data-through="true"`)
	}
	buf.WriteString(" />\n")
}

func writeSVGHole(buf *bytes.Buffer, h plans.Hole) {
	fmt.Fprintf(buf, `    <circle cx="%s" cy="%s" r="%s" data-name="%s" data-diameter-mm="%s" data-depth-mm="%s"`,
		FmtMM(h.Center.X),
		FmtMM(h.Center.Y),
		FmtMM(h.DiameterMM/2),
		escapeXML(h.Name),
		FmtMM(h.DiameterMM),
		FmtMM(h.DepthMM),
	)
	if h.Through {
		buf.WriteString(` data-through="true"`)
	}
	if h.EdgeMarker {
		buf.WriteString(` data-edge-marker="true"`)
	}
	buf.WriteString(" />\n")
}

func writeSVGLine(buf *bytes.Buffer, ln plans.Line) {
	fmt.Fprintf(buf, `    <line x1="%s" y1="%s" x2="%s" y2="%s" data-name="%s" data-depth-mm="%s" />`+"\n",
		FmtMM(ln.Start.X),
		FmtMM(ln.Start.Y),
		FmtMM(ln.End.X),
		FmtMM(ln.End.Y),
		escapeXML(ln.Name),
		FmtMM(ln.DepthMM),
	)
}

func writeSVGText(buf *bytes.Buffer, t plans.TextItem) {
	anchor := t.Anchor
	if anchor == "" {
		anchor = "start"
	}
	fmt.Fprintf(buf, `    <text x="%s" y="%s" font-size="%s" text-anchor="%s">`,
		FmtMM(t.Pos.X),
		FmtMM(t.Pos.Y),
		FmtMM(t.HeightMM),
		escapeXML(anchor),
	)
	writeEscapedXML(buf, t.Text)
	buf.WriteString("</text>\n")
}

func escapeXML(s string) string {
	var b bytes.Buffer
	writeEscapedXML(&b, s)
	return b.String()
}

func writeEscapedXML(buf *bytes.Buffer, s string) {
	_ = xml.EscapeText(buf, []byte(s))
}
