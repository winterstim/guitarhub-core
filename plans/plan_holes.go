package plans

import (
	"fmt"
)

func makeHolesLayer(normalized Spec, cavityFace string, flattened []Point) Layer {
	// 7. HOLES
	var holes []Hole
	for i, pt := range normalized.Neck.Pocket.MountingHoles {
		holes = append(holes, Hole{
			Name:       fmt.Sprintf("neck-bolt-%d", i+1),
			Center:     pt,
			DiameterMM: 4.5,
			DepthMM:    normalized.Body.ThicknessMM,
			Through:    true,
			Face:       FaceTop,
		})
	}
	for _, bh := range normalized.Bridge.Holes {
		depth := bh.DepthMM
		if bh.Through || depth <= 0 {
			depth = normalized.Body.ThicknessMM
		}
		holes = append(holes, Hole{
			Name:       bh.Name,
			Center:     bh.Center,
			DiameterMM: bh.DiameterMM,
			DepthMM:    depth,
			Through:    bh.Through,
			Face:       FaceTop,
		})
	}
	for _, k := range normalized.Knobs {
		knobDepth := normalized.Body.ThicknessMM
		knobThrough := true
		if cavityFace == FaceTop {
			// Front-routed controls mount to the pickguard/top plate; no pot holes go through the body.
			knobDepth = 0
			knobThrough = false
		}
		holes = append(holes, Hole{
			Name:       fmt.Sprintf("knob-%s", k.Name),
			Center:     k.Center,
			DiameterMM: k.HoleDiameterMM,
			DepthMM:    knobDepth,
			Through:    knobThrough,
			Face:       FaceTop,
		})
	}
	if sw := normalized.Switch; sw != nil && sw.HoleDiameterMM > 0 {
		swDepth := sw.DepthMM
		if swDepth <= 0 {
			swDepth = normalized.Body.ThicknessMM
		}
		swThrough := swDepth >= normalized.Body.ThicknessMM-1e-6
		switch cavityFace {
		case FaceTop:
			// Front-routed switches mount to the pickguard/top plate without body through-bores.
			swDepth = 0
			swThrough = false
		case FaceBack:
			swDepth = normalized.Body.ThicknessMM
			swThrough = true
		}
		holes = append(holes, Hole{
			Name:       "switch-hole",
			Center:     sw.Center,
			DiameterMM: sw.HoleDiameterMM,
			DepthMM:    swDepth,
			Through:    swThrough,
			Face:       FaceTop,
		})
	}
	jackHoles, holeLines := makeJackGeometry(normalized, flattened)
	holes = append(holes, jackHoles...)
	holesLayer := Layer{
		Name:    LayerHoles,
		Face:    FaceTop,
		DepthMM: normalized.Body.ThicknessMM,
		Holes:   holes,
		Lines:   holeLines,
	}

	return holesLayer
}

func makeJackGeometry(normalized Spec, flattened []Point) ([]Hole, []Line) {
	var holes []Hole
	var holeLines []Line
	if j := normalized.Jack; j != nil && j.DiameterMM > 0 {
		jDepth := j.DepthMM
		if jDepth <= 0 {
			jDepth = 35.0
		}
		if j.Type == jackEdge {
			edgePt, inward, tang := ClosestOutlinePointAndInwardNormal(j.Center, flattened)
			holes = append(holes, Hole{
				Name:       "jack-edge-marker",
				Center:     edgePt,
				DiameterMM: 4.0,
				DepthMM:    jDepth,
				Face:       FaceTop,
				EdgeMarker: true,
			})
			halfBore := j.DiameterMM / 2
			holeLines = append(holeLines,
				Line{
					Name:    "jack-edge-axis",
					Start:   Point{X: edgePt.X - 8.0*inward.X, Y: edgePt.Y - 8.0*inward.Y},
					End:     Point{X: edgePt.X + jDepth*inward.X, Y: edgePt.Y + jDepth*inward.Y},
					DepthMM: jDepth,
					Face:    FaceTop,
				},
				Line{
					Name:    "jack-edge-entry",
					Start:   Point{X: edgePt.X - halfBore*tang.X, Y: edgePt.Y - halfBore*tang.Y},
					End:     Point{X: edgePt.X + halfBore*tang.X, Y: edgePt.Y + halfBore*tang.Y},
					DepthMM: jDepth,
					Face:    FaceTop,
				},
			)
		} else {
			holes = append(holes, Hole{
				Name:       "jack-face",
				Center:     j.Center,
				DiameterMM: j.DiameterMM,
				DepthMM:    jDepth,
				Through:    jDepth >= normalized.Body.ThicknessMM-1e-6,
				Face:       FaceTop,
			})
		}
	}

	return holes, holeLines
}
