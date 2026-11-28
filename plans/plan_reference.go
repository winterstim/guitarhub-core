package plans

import (
	"fmt"
	"math"
)

func makeReferenceLayers(normalized Spec, fretboard FretboardLayout, datum string, bodyBounds Bounds) (Layer, Layer, Layer, Layer, Point) {
	// 8. FRET_SLOTS
	fretLines := make([]Line, 0, len(fretboard.Slots)+1)
	fretLines = append(fretLines, Line{
		Name:    "nut-slot",
		Start:   fretboard.NutBass,
		End:     fretboard.NutTreble,
		DepthMM: normalized.Neck.FretSlotDepthMM,
		Face:    FaceTop,
	})
	for _, slot := range fretboard.Slots {
		fretLines = append(fretLines, Line{
			Name:    fmt.Sprintf("fret-%d", slot.Number),
			Start:   slot.Bass,
			End:     slot.Treble,
			DepthMM: normalized.Neck.FretSlotDepthMM,
			Face:    FaceTop,
		})
	}
	fretLayer := Layer{
		Name:    LayerFretSlots,
		Face:    FaceTop,
		DepthMM: normalized.Neck.FretSlotDepthMM,
		Routes: []Route{
			{
				Name:      "fretboard-outline",
				Points:    fretboard.Outline,
				Closed:    true,
				DepthMM:   0,
				Face:      FaceTop,
				Operation: operationReference,
			},
		},
		Lines: fretLines,
	}

	// 9. DATUM
	datumOrigin := computeDatumOrigin(datum, normalized, fretboard)
	datumLayer := Layer{
		Name:    LayerDatum,
		Face:    FaceTop,
		DepthMM: 0,
		Lines: []Line{
			{
				Name:    "datum-cross-x",
				Start:   Point{X: datumOrigin.X - 6.0, Y: datumOrigin.Y},
				End:     Point{X: datumOrigin.X + 6.0, Y: datumOrigin.Y},
				DepthMM: 0,
				Face:    FaceTop,
			},
			{
				Name:    "datum-cross-y",
				Start:   Point{X: datumOrigin.X, Y: datumOrigin.Y - 6.0},
				End:     Point{X: datumOrigin.X, Y: datumOrigin.Y + 6.0},
				DepthMM: 0,
				Face:    FaceTop,
			},
		},
		Holes: []Hole{
			{
				Name:       "datum-origin",
				Center:     datumOrigin,
				DiameterMM: 4.0,
				DepthMM:    0,
				Face:       FaceTop,
			},
		},
	}

	// 10. CENTERLINE
	clMinX := math.Min(bodyBounds.MinX, math.Min(fretboard.BridgeBass.X, fretboard.BridgeTreble.X)) - 15.0
	clMaxX := math.Max(bodyBounds.MaxX, math.Max(fretboard.NutBass.X, fretboard.NutTreble.X)) + 15.0
	centerlineLayer := Layer{
		Name:    LayerCenterline,
		Face:    FaceTop,
		DepthMM: 0,
		Lines: []Line{
			{
				Name:    "centerline",
				Start:   Point{X: clMinX, Y: 0},
				End:     Point{X: clMaxX, Y: 0},
				DepthMM: 0,
				Face:    FaceTop,
			},
		},
	}

	// 11. TEXT
	scaleDesc := fmt.Sprintf("%.1f mm", normalized.Neck.Scale.CenterScaleMM())
	if normalized.Neck.Scale.IsMultiscale() {
		scaleDesc = fmt.Sprintf("%.1f-%.1f mm (P%.0f)",
			normalized.Neck.Scale.EffectiveTrebleMM(),
			normalized.Neck.Scale.EffectiveBassMM(),
			normalized.Neck.Scale.PerpendicularFret)
	}
	textYTop := bodyBounds.MinY - 12.0
	textLayer := Layer{
		Name:    LayerText,
		Face:    FaceTop,
		DepthMM: 0,
		Texts: []TextItem{
			{
				Text:     fmt.Sprintf("%s | %d-str | %d frets | Scale %s", normalized.Name, normalized.Strings, normalized.Neck.FretCount, scaleDesc),
				Pos:      Point{X: bodyBounds.MinX, Y: textYTop},
				HeightMM: 5.0,
				Anchor:   "start",
			},
			{
				Text:     fmt.Sprintf("Body %.1f x %.1f x %.1f mm | Nut %.1f mm", bodyBounds.Width(), bodyBounds.Height(), normalized.Body.ThicknessMM, normalized.Neck.NutWidthMM),
				Pos:      Point{X: bodyBounds.MinX, Y: textYTop - 8.0},
				HeightMM: 4.0,
				Anchor:   "start",
			},
		},
	}

	return fretLayer, datumLayer, centerlineLayer, textLayer, datumOrigin
}

func planBounds(layers []Layer) Bounds {
	totalBounds := emptyBounds()
	for _, l := range layers {
		for _, r := range l.Routes {
			for _, pt := range r.Points {
				totalBounds.Expand(pt)
			}
		}
		for _, ln := range l.Lines {
			totalBounds.Expand(ln.Start)
			totalBounds.Expand(ln.End)
		}
		for _, h := range l.Holes {
			rad := h.DiameterMM / 2
			totalBounds.Expand(Point{X: h.Center.X - rad, Y: h.Center.Y - rad})
			totalBounds.Expand(Point{X: h.Center.X + rad, Y: h.Center.Y + rad})
		}
		for _, txt := range l.Texts {
			totalBounds.Expand(txt.Pos)
		}
	}

	return totalBounds
}
