package plans

import (
	"fmt"
	"math"
)

func buildGHBridge(bridgeType string, saddleXMM float64) BridgeSpec {
	switch bridgeType {
	case "fixed":
		return BridgeSpec{
			Type:            "hardtail",
			Center:          Point{X: saddleXMM, Y: 0},
			LengthMM:        39.0,
			WidthMM:         73.0,
			CornerRadiusMM:  3.0,
			RouteDepthMM:    0,
			StringSpacingMM: 52.5,
			StringThrough:   true,
			Holes: []HoleSpec{
				{Name: "bridge-mount-bass", Center: Point{X: saddleXMM - 10, Y: -26}, DiameterMM: 3.0, DepthMM: 20.0},
				{Name: "bridge-mount-treble", Center: Point{X: saddleXMM - 10, Y: 26}, DiameterMM: 3.0, DepthMM: 20.0},
			},
		}
	case bridgeTuneOMatic:
		return BridgeSpec{
			Type:            bridgeTuneOMatic,
			Center:          Point{X: saddleXMM, Y: 0},
			LengthMM:        51.0,
			WidthMM:         86.0,
			CornerRadiusMM:  3.0,
			RouteDepthMM:    0,
			StringSpacingMM: 52.0,
			Holes: []HoleSpec{
				{Name: "tom-post-bass", Center: Point{X: saddleXMM, Y: -37}, DiameterMM: 11.0, DepthMM: 25.0},
				{Name: "tom-post-treble", Center: Point{X: saddleXMM, Y: 37}, DiameterMM: 11.0, DepthMM: 25.0},
			},
		}
	default: // bridgeTremolo
		rc := Point{X: saddleXMM - 6.0, Y: 0}
		return BridgeSpec{
			Type:            bridgeVintageTrem,
			Center:          Point{X: saddleXMM, Y: 0},
			RouteCenter:     &rc,
			LengthMM:        42.0,
			WidthMM:         86.0,
			CornerRadiusMM:  3.0,
			RouteDepthMM:    0,
			StringSpacingMM: 52.5,
			Holes: []HoleSpec{
				{Name: "trem-post-bass", Center: Point{X: saddleXMM + 12, Y: -28}, DiameterMM: 10.0, DepthMM: 28.0},
				{Name: "trem-post-treble", Center: Point{X: saddleXMM + 12, Y: 28}, DiameterMM: 10.0, DepthMM: 28.0},
			},
		}
	}
}

func buildGHPickups(slots []string, shape string) []PickupSpec {
	slotNames := []string{"bridge", "middle", "neck"}
	singleX := []float64{-55.0, 0.0, 55.0}
	humbuckerX := []float64{-50.5, 0.0, 50.5}
	mountType := "direct"
	switch shape {
	case "st", "te":
		mountType = mountPickguard
	case "lp":
		mountType = "ring"
	}

	var out []PickupSpec
	for i, kind := range slots {
		if kind == "" || kind == "none" {
			continue
		}
		name := fmt.Sprintf("slot-%d", i+1)
		if i < len(slotNames) {
			name = slotNames[i]
		}
		isHum := kind == "humbucker"
		slanted := !isHum && i == 0

		// Base fit centre from GuitarHub pickup.json (cm -> mm).
		baseX, baseY := -245.0, -1.0
		lengthMM, widthMM, depthMM := 18.0, 70.0, 20.0
		if isHum {
			baseX = -247.0
			lengthMM, widthMM, depthMM = 41.0, 81.0, 22.0
		}

		var dx, dy, rotY float64
		if i < 3 {
			if isHum {
				dx = humbuckerX[i]
			} else {
				dx = singleX[i]
			}
		}
		if slanted {
			dy = 39.5618
			rotY = -0.16619636
		}
		c, s := math.Cos(rotY), math.Sin(rotY)
		cx := baseX*c + baseY*s + dx
		cy := -baseX*s + baseY*c + dy
		angleDeg := -rotY * 180.0 / math.Pi

		out = append(out, PickupSpec{
			Slot:           name,
			Type:           kind,
			MountType:      mountType,
			Center:         Point{X: cx, Y: cy},
			LengthMM:       lengthMM,
			WidthMM:        widthMM,
			CornerRadiusMM: 4.0,
			DepthMM:        depthMM,
			AngleDeg:       angleDeg,
		})
	}
	return out
}

func buildGHControls(shape string, secondTone bool) ([]KnobSpec, *SwitchSpec, *JackSpec, ControlCavitySpec) {
	switch shape {
	case "te":
		knobs := []KnobSpec{
			{Name: controlVolume, Center: Point{X: -343.7, Y: 91.3}, HoleDiameterMM: 9.5, KnobDiameterMM: 19.0},
			{Name: controlTone1, Center: Point{X: -406.7, Y: 91.4}, HoleDiameterMM: 9.5, KnobDiameterMM: 19.0},
		}
		if secondTone {
			knobs = append(knobs, KnobSpec{Name: controlTone2, Center: Point{X: -375.2, Y: 91.4}, HoleDiameterMM: 9.5, KnobDiameterMM: 19.0})
		}
		sw := &SwitchSpec{Type: "blade", Center: Point{X: -300.0, Y: 91.3}, SlotLengthMM: 41.0, SlotWidthMM: 2.5, DepthMM: 35.0}
		jack := &JackSpec{Type: jackEdge, Center: Point{X: -430.0, Y: 135.0}, DiameterMM: 22.0, DepthMM: 35.0}
		cavity := ControlCavitySpec{DepthMM: 35.0, Access: accessFront, Side: FaceTop}
		return knobs, sw, jack, cavity
	case "lp":
		knobs := []KnobSpec{
			{Name: controlVolume, Center: Point{X: -388.0, Y: 78.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
			{Name: controlTone1, Center: Point{X: -362.0, Y: 122.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
			{Name: controlTone2, Center: Point{X: -448.0, Y: 78.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
			{Name: "tone3", Center: Point{X: -423.0, Y: 119.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
		}
		sw := &SwitchSpec{Type: switchToggle, Center: Point{X: -153.0, Y: -76.0}, HoleDiameterMM: 12.5, DepthMM: 35.0}
		jack := &JackSpec{Type: jackEdge, Center: Point{X: -465.0, Y: 139.0}, DiameterMM: 22.0, DepthMM: 35.0}
		cavity := ControlCavitySpec{DepthMM: 38.0, Access: accessRear, Side: accessRear}
		return knobs, sw, jack, cavity
	case "ex":
		knobs := []KnobSpec{
			{Name: controlVolume, Center: Point{X: -368.0, Y: 80.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0},
			{Name: controlTone1, Center: Point{X: -400.0, Y: 76.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0},
		}
		if secondTone {
			knobs = append(knobs, KnobSpec{Name: controlTone2, Center: Point{X: -386.0, Y: 110.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0})
		}
		sw := &SwitchSpec{Type: switchToggle, Center: Point{X: -326.0, Y: 98.0}, HoleDiameterMM: 12.5, DepthMM: 35.0}
		jack := &JackSpec{Type: jackEdge, Center: Point{X: -430.0, Y: 120.0}, DiameterMM: 22.0, DepthMM: 35.0}
		cavity := ControlCavitySpec{DepthMM: 34.0, Access: accessRear, Side: accessRear}
		return knobs, sw, jack, cavity
	case "v":
		knobs := []KnobSpec{
			{Name: controlVolume, Center: Point{X: -380.0, Y: 68.0}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0},
			{Name: controlTone1, Center: Point{X: -363.1, Y: 107.1}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0},
		}
		if secondTone {
			knobs = append(knobs, KnobSpec{Name: controlTone2, Center: Point{X: -405.4, Y: 102.2}, HoleDiameterMM: 9.5, KnobDiameterMM: 24.0})
		}
		sw := &SwitchSpec{Type: switchToggle, Center: Point{X: -420.0, Y: 76.0}, HoleDiameterMM: 12.5, DepthMM: 35.0}
		jack := &JackSpec{Type: jackEdge, Center: Point{X: -500.0, Y: 187.0}, DiameterMM: 22.0, DepthMM: 35.0}
		cavity := ControlCavitySpec{DepthMM: 34.0, Access: accessRear, Side: accessRear}
		return knobs, sw, jack, cavity
	default: // "st"
		knobs := []KnobSpec{
			{Name: controlVolume, Center: Point{X: -311.6, Y: 53.6}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
			{Name: controlTone1, Center: Point{X: -332.3, Y: 92.6}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0},
		}
		if secondTone {
			knobs = append(knobs, KnobSpec{Name: controlTone2, Center: Point{X: -361.1, Y: 125.9}, HoleDiameterMM: 9.5, KnobDiameterMM: 25.0})
		}
		sw := &SwitchSpec{Type: "blade", Center: Point{X: -288.4, Y: 95.6}, SlotLengthMM: 41.0, SlotWidthMM: 2.5, AngleDeg: -22.0, DepthMM: 35.0}
		jack := &JackSpec{Type: jackFace, Center: Point{X: -405.0, Y: 118.0}, DiameterMM: 22.0, DepthMM: 35.0}
		cavity := ControlCavitySpec{DepthMM: 35.0, Access: accessFront, Side: FaceTop}
		return knobs, sw, jack, cavity
	}
}
