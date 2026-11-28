package render

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"strings"

	plans "github.com/winterstim/guitarhub-core/plans"
)

// WriteBOM writes a deterministic Markdown Bill of Materials and luthier setup
// sheet for p to w.
func WriteBOM(w io.Writer, p plans.Plan) error {
	var buf bytes.Buffer

	name := strings.TrimSpace(p.Spec.Name)
	if name == "" {
		name = "Custom Electric Guitar"
	}

	fmt.Fprintf(&buf, "# %s \u2014 Production BOM & Setup Sheet\n\n", name)

	writeGuitarSummary(&buf, p)
	writeWarningsSection(&buf, p)
	writeNeckAndScale(&buf, p)
	writeFretTable(&buf, p)
	writeRoutingAndHardware(&buf, p)
	writeBOMChecklist(&buf, p)
	writeSetupSheet(&buf, p)

	_, err := w.Write(buf.Bytes())
	return err
}

func writeGuitarSummary(buf *bytes.Buffer, p plans.Plan) {
	buf.WriteString("## Guitar Summary\n\n")
	buf.WriteString("| Property | Value |\n")
	buf.WriteString("| --- | --- |\n")
	fmt.Fprintf(buf, "| Body Shape | %s |\n", escapeMD(nonEmptyOr(p.Spec.Body.Shape, "custom")))
	fmt.Fprintf(buf, "| Body Wood | %s |\n", escapeMD(nonEmptyOr(p.Spec.Body.Wood, "(unspecified)")))
	fmt.Fprintf(buf, "| Handedness | %s |\n", escapeMD(nonEmptyOr(p.Spec.Handedness, "right")))
	fmt.Fprintf(buf, "| Strings | %d |\n", p.Spec.Strings)
	fmt.Fprintf(buf, "| Body Thickness | %s mm |\n", FmtMM(p.Spec.Body.ThicknessMM))
	fmt.Fprintf(buf, "| Body Bounds (W x H) | %s x %s mm |\n",
		FmtMM(p.BodyBounds.Width()), FmtMM(p.BodyBounds.Height()))
	fmt.Fprintf(buf, "| Body Area | %s mm\u00b2 (%s cm\u00b2) |\n",
		FmtNum(p.BodyAreaMM2, 1), FmtNum(p.BodyAreaMM2/100.0, 2))
	fmt.Fprintf(buf, "| CNC Datum | %s |\n\n", escapeMD(formatCNCDatumSummary(p)))
}

func formatCNCDatumSummary(p plans.Plan) string {
	datum := strings.TrimSpace(p.Datum)
	if datum == "" {
		datum = plans.DatumCenterlineBridge
	}
	var desc string
	switch datum {
	case plans.DatumCenterlineBridge:
		desc = "origin (0, 0) at bridge saddle centerline"
	case plans.DatumCenterlineNut:
		desc = "origin (0, 0) at nut centerline"
	case plans.DatumNeckPocket:
		desc = "origin (0, 0) at neck pocket center"
	default:
		desc = "origin (0, 0)"
	}
	return fmt.Sprintf("%s (%s; world X=%s mm, Y=%s mm)", datum, desc, FmtMM(p.DatumOrigin.X), FmtMM(p.DatumOrigin.Y))
}

func writeWarningsSection(buf *bytes.Buffer, p plans.Plan) {
	buf.WriteString("## Warnings & Shop Advisories\n\n")
	grouped := deduplicateWarnings(p.Warnings)
	if len(grouped) == 0 {
		buf.WriteString("_No build warnings._\n\n")
		return
	}
	for _, g := range grouped {
		cat := nonEmptyOr(g.warning.Category, "advisory")
		countSuffix := ""
		if g.count > 1 {
			countSuffix = fmt.Sprintf(" (%dx)", g.count)
		}
		fmt.Fprintf(buf, "- **%s** (%s)%s: %s\n",
			escapeMD(g.warning.Code), escapeMD(cat), countSuffix, escapeMD(g.warning.Msg))
	}
	buf.WriteByte('\n')
}

func writeNeckAndScale(buf *bytes.Buffer, p plans.Plan) {
	neck := p.Spec.Neck
	scale := neck.Scale

	buf.WriteString("## Neck & Scale Specifications\n\n")
	buf.WriteString("| Specification | Value |\n")
	buf.WriteString("| --- | --- |\n")

	if scale.IsMultiscale() {
		fmt.Fprintf(buf, "| Scale Type | Multiscale (Fanned Fret) |\n")
		fmt.Fprintf(buf, "| Bass Scale Length | %s |\n", fmtMMAndIn(scale.EffectiveBassMM()))
		fmt.Fprintf(buf, "| Treble Scale Length | %s |\n", fmtMMAndIn(scale.EffectiveTrebleMM()))
		fmt.Fprintf(buf, "| Perpendicular Fret | %s |\n", FmtNum(scale.PerpendicularFret, 1))
	} else {
		fmt.Fprintf(buf, "| Scale Length | %s |\n", fmtMMAndIn(scale.CenterScaleMM()))
	}

	fmt.Fprintf(buf, "| Fret Count | %d |\n", neck.FretCount)
	fmt.Fprintf(buf, "| Nut Width | %s |\n", fmtMMAndIn(neck.NutWidthMM))
	fmt.Fprintf(buf, "| Fretboard End Width | %s |\n", fmtMMAndIn(neck.EndWidthMM))
	if neck.FretboardRadiusMM > 0 {
		fmt.Fprintf(buf, "| Fretboard Radius | %s |\n", fmtMMAndIn(neck.FretboardRadiusMM))
	} else {
		buf.WriteString("| Fretboard Radius | Flat / unspecified |\n")
	}
	fmt.Fprintf(buf, "| Fretboard Wood | %s |\n", escapeMD(nonEmptyOr(neck.FretboardWood, "(unspecified)")))
	fmt.Fprintf(buf, "| Neck Wood | %s |\n", escapeMD(nonEmptyOr(neck.Wood, "(unspecified)")))
	fmt.Fprintf(buf, "| Fret Slot Depth | %s mm |\n\n", FmtMM(neck.FretSlotDepthMM))
}

func writeFretTable(buf *bytes.Buffer, p plans.Plan) {
	buf.WriteString("## Fret Position Table\n\n")
	if len(p.Fretboard.Slots) == 0 {
		buf.WriteString("_No fret slots computed._\n\n")
		return
	}

	if p.Spec.Neck.Scale.IsMultiscale() {
		buf.WriteString("| Fret | Center Dist from Nut (mm) | Bass Dist (mm) | Treble Dist (mm) | Fan Angle (deg) |\n")
		buf.WriteString("| ---: | ---: | ---: | ---: | ---: |\n")
		for _, s := range p.Fretboard.Slots {
			centerDist := (s.BassDistFromNutMM + s.TrebleDistFromNutMM) / 2.0
			fmt.Fprintf(buf, "| %d | %s | %s | %s | %s |\n",
				s.Number,
				FmtMM(centerDist),
				FmtMM(s.BassDistFromNutMM),
				FmtMM(s.TrebleDistFromNutMM),
				FmtNum(s.AngleDeg, 3))
		}
		buf.WriteByte('\n')
		return
	}

	buf.WriteString("| Fret | Distance from Nut (mm) | Distance from Nut (in) | Spacing from Prev (mm) |\n")
	buf.WriteString("| ---: | ---: | ---: | ---: |\n")
	prev := 0.0
	for _, s := range p.Fretboard.Slots {
		dist := s.BassDistFromNutMM
		spacing := dist - prev
		prev = dist
		fmt.Fprintf(buf, "| %d | %s | %s | %s |\n",
			s.Number,
			FmtMM(dist),
			FmtNum(dist/plans.MMPerInch, 3),
			FmtMM(spacing))
	}
	buf.WriteByte('\n')
}

func writeRoutingAndHardware(buf *bytes.Buffer, p plans.Plan) {
	buf.WriteString("## Routing & Hardware Summary\n\n")
	writeNeckAndBridge(buf, p)
	writePickupCavities(buf, p)
	writeControls(buf, p)
	writeCoverPlatesSection(buf, collectCoverPlates(p))

	if notes := strings.TrimSpace(p.Spec.Notes); notes != "" {
		buf.WriteString("### Build Notes\n\n")
		buf.WriteString(notes + "\n\n")
	}
}

func writeNeckAndBridge(buf *bytes.Buffer, p plans.Plan) {
	// Neck pocket & bridge summary
	pocket := p.Spec.Neck.Pocket
	bridge := p.Spec.Bridge

	buf.WriteString("### Neck Pocket & Bridge\n\n")
	buf.WriteString("| Feature | Details |\n")
	buf.WriteString("| --- | --- |\n")
	fmt.Fprintf(buf, "| Neck Pocket Dimensions | %s x %s mm (L x W), Depth %s mm, Corner R %s mm |\n",
		FmtMM(pocket.LengthMM), FmtMM(pocket.WidthMM), FmtMM(pocket.DepthMM), FmtMM(pocket.CornerRadiusMM))
	fmt.Fprintf(buf, "| Neck Pocket Center | (%s, %s) mm (%d mounting holes) |\n",
		FmtMM(pocket.Center.X), FmtMM(pocket.Center.Y), len(pocket.MountingHoles))

	routeDesc := FmtMM(bridge.RouteDepthMM) + " mm"
	if bridge.RouteDepthMM <= 0 {
		routeDesc = "0 mm (top-mount reference only)"
	} else if bridge.RouteDepthMM >= p.Spec.Body.ThicknessMM-1e-6 {
		routeDesc += " (through-body)"
	}
	fmt.Fprintf(buf, "| Bridge Type | %s |\n", escapeMD(nonEmptyOr(bridge.Type, "(unspecified)")))
	fmt.Fprintf(buf, "| Bridge Saddle X | %s mm |\n", FmtMM(bridge.Center.X))
	fmt.Fprintf(buf, "| Bridge Route Depth | %s |\n", routeDesc)
	fmt.Fprintf(buf, "| Bridge Footprint (L x W) | %s x %s mm |\n", FmtMM(bridge.LengthMM), FmtMM(bridge.WidthMM))
	fmt.Fprintf(buf, "| String Spacing at Bridge | %s mm |\n", FmtMM(bridge.StringSpacingMM))

	if tremBlockLayer, ok := p.Layer(plans.LayerTremBlockRoute); ok {
		for _, r := range tremBlockLayer.Routes {
			b := plans.PolygonBounds(r.Points)
			fmt.Fprintf(buf, "| Tremolo Block Route | %s x %s mm (L x W), Depth %s mm (through-body) |\n",
				FmtMM(b.Width()), FmtMM(b.Height()), FmtMM(r.DepthMM))
		}
	}
	if tremSpringLayer, ok := p.Layer(plans.LayerTremSpringCavity); ok {
		for _, r := range tremSpringLayer.Routes {
			b := plans.PolygonBounds(r.Points)
			face := nonEmptyOr(effectiveFace(r.Face, tremSpringLayer.Face), plans.FaceBack)
			label := "Tremolo Spring Cavity"
			if r.Name != "trem-spring-cavity" {
				label = "Tremolo Block Pocket"
			}
			fmt.Fprintf(buf, "| %s | %s x %s mm (L x W), Depth %s mm, Face: %s |\n",
				label, FmtMM(b.Width()), FmtMM(b.Height()), FmtMM(r.DepthMM), escapeMD(face))
		}
		if len(tremSpringLayer.Holes) > 0 {
			h := tremSpringLayer.Holes[0]
			face := nonEmptyOr(effectiveFace(h.Face, tremSpringLayer.Face), plans.FaceBack)
			fmt.Fprintf(buf, "| Tremolo Claw Screws | %d x \u00d8%s x %s mm, Face: %s |\n",
				len(tremSpringLayer.Holes), FmtMM(h.DiameterMM), FmtMM(h.DepthMM), escapeMD(face))
		}
	}
	if ferruleLayer, ok := p.Layer(plans.LayerStringFerrules); ok && len(ferruleLayer.Holes) > 0 {
		h := ferruleLayer.Holes[0]
		face := nonEmptyOr(effectiveFace(h.Face, ferruleLayer.Face), plans.FaceBack)
		fmt.Fprintf(buf, "| String-Through Ferrules | %d x \u00d8%s mm, Depth %s mm, Face: %s |\n",
			len(ferruleLayer.Holes), FmtMM(h.DiameterMM), FmtMM(h.DepthMM), escapeMD(face))
	}
	buf.WriteByte('\n')
}

func writePickupCavities(buf *bytes.Buffer, p plans.Plan) {
	// Pickup cavities
	buf.WriteString("### Pickup Cavities\n\n")
	if len(p.Spec.Pickups) == 0 {
		buf.WriteString("_No pickup cavities specified._\n\n")
	} else {
		buf.WriteString("| Slot | Type | Center X (mm) | Center Y (mm) | Length (mm) | Width (mm) | Depth (mm) | Angle (deg) |\n")
		buf.WriteString("| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |\n")
		for _, pu := range p.Spec.Pickups {
			fmt.Fprintf(buf, "| %s | %s | %s | %s | %s | %s | %s | %s |\n",
				escapeMD(pu.Slot),
				escapeMD(pu.Type),
				FmtMM(pu.Center.X),
				FmtMM(pu.Center.Y),
				FmtMM(pu.LengthMM),
				FmtMM(pu.WidthMM),
				FmtMM(pu.DepthMM),
				FmtNum(pu.AngleDeg, 2))
		}
		buf.WriteByte('\n')
	}
}

func writeControls(buf *bytes.Buffer, p plans.Plan) {
	// Control cavity & electronics
	cav := p.Spec.ControlCavity
	cavSide := escapeMD(nonEmptyOr(cav.Side, "rear"))
	buf.WriteString("### Control Cavity & Electronics\n\n")
	buf.WriteString("| Component | Specification |\n")
	buf.WriteString("| --- | --- |\n")
	if len(cav.Polygon) >= 3 {
		fmt.Fprintf(buf, "| Control Cavity | Custom polygon (%d vertices), Depth %s mm, Side: %s |\n",
			len(cav.Polygon), FmtMM(cav.DepthMM), cavSide)
	} else if cavRoute, ok := findLayerRoute(p, plans.LayerControlCavity, "control-cavity"); ok && cav.LengthMM == 0 {
		b := plans.PolygonBounds(cavRoute.Points)
		fmt.Fprintf(buf, "| Control Cavity | Auto-shaped from controls (%s x %s mm, %d vertices), Depth %s mm, Side: %s |\n",
			FmtMM(b.Width()), FmtMM(b.Height()), len(cavRoute.Points), FmtMM(cav.DepthMM), cavSide)
	} else {
		fmt.Fprintf(buf, "| Control Cavity | %s x %s mm (L x W), Corner R %s mm, Depth %s mm, Side: %s |\n",
			FmtMM(cav.LengthMM), FmtMM(cav.WidthMM), FmtMM(cav.CornerRadiusMM),
			FmtMM(cav.DepthMM), cavSide)
	}

	if swLayer, ok := p.Layer(plans.LayerSwitchCavity); ok && len(swLayer.Routes) > 0 {
		swRoute := swLayer.Routes[0]
		if r, found := findLayerRoute(p, plans.LayerSwitchCavity, "switch-cavity"); found {
			swRoute = r
		}
		b := plans.PolygonBounds(swRoute.Points)
		center := b.Center()
		fmt.Fprintf(buf, "| Switch Cavity | Separate round pocket at (%s, %s) mm, \u00d8%s mm, Depth %s mm |\n",
			FmtMM(center.X), FmtMM(center.Y), FmtMM(b.Width()), FmtMM(swRoute.DepthMM))
	}

	if len(p.Spec.Knobs) > 0 {
		parts := make([]string, 0, len(p.Spec.Knobs))
		for _, k := range p.Spec.Knobs {
			parts = append(parts, fmt.Sprintf("%s (%s, %s) \u00d8%s mm",
				escapeMD(k.Name), FmtMM(k.Center.X), FmtMM(k.Center.Y), FmtMM(k.HoleDiameterMM)))
		}
		fmt.Fprintf(buf, "| Knobs (%d) | %s |\n", len(p.Spec.Knobs), strings.Join(parts, "; "))
	} else {
		buf.WriteString("| Knobs | None |\n")
	}

	writeSwitchAndJack(buf, p)
	buf.WriteByte('\n')
}

func writeSwitchAndJack(buf *bytes.Buffer, p plans.Plan) {
	if sw := p.Spec.Switch; sw != nil {
		if sw.SlotLengthMM > 0 && sw.SlotWidthMM > 0 {
			fmt.Fprintf(buf, "| Switch | %s at (%s, %s) mm, slot %s x %s mm |\n",
				escapeMD(sw.Type), FmtMM(sw.Center.X), FmtMM(sw.Center.Y),
				FmtMM(sw.SlotLengthMM), FmtMM(sw.SlotWidthMM))
		} else {
			fmt.Fprintf(buf, "| Switch | %s at (%s, %s) mm, bore \u00d8%s mm |\n",
				escapeMD(sw.Type), FmtMM(sw.Center.X), FmtMM(sw.Center.Y), FmtMM(sw.HoleDiameterMM))
		}
	} else {
		buf.WriteString("| Switch | None |\n")
	}

	if j := p.Spec.Jack; j != nil {
		if j.Type == "edge" {
			fmt.Fprintf(buf, "| Output Jack | edge (side bore into rim) near (%s, %s) mm, bore \u00d8%s mm |\n",
				FmtMM(j.Center.X), FmtMM(j.Center.Y), FmtMM(j.DiameterMM))
		} else {
			fmt.Fprintf(buf, "| Output Jack | face at (%s, %s) mm, bore \u00d8%s mm |\n",
				FmtMM(j.Center.X), FmtMM(j.Center.Y), FmtMM(j.DiameterMM))
		}
	} else {
		buf.WriteString("| Output Jack | None |\n")
	}
}

func writeBOMChecklist(buf *bytes.Buffer, p plans.Plan) {
	buf.WriteString("## Bill of Materials (BOM) Checklist\n\n")
	buf.WriteString("| Item | Specification / Size | Qty | Check |\n")
	buf.WriteString("| --- | --- | ---: | :---: |\n")

	blankW := p.BodyBounds.Width() + 20.0
	blankH := p.BodyBounds.Height() + 20.0
	fmt.Fprintf(buf, "| Body Blank | %s, min %s x %s x %s mm | 1 | [ ] |\n",
		escapeMD(nonEmptyOr(p.Spec.Body.Wood, "Tonewood")),
		FmtMM(blankW), FmtMM(blankH), FmtMM(p.Spec.Body.ThicknessMM))

	fmt.Fprintf(buf, "| Neck Blank | %s, %s scale | 1 | [ ] |\n",
		escapeMD(nonEmptyOr(p.Spec.Neck.Wood, "Neck wood")),
		fmtMMAndIn(p.Spec.Neck.Scale.CenterScaleMM()))

	fmt.Fprintf(buf, "| Fretboard Blank | %s, %s to %s mm width, %d frets | 1 | [ ] |\n",
		escapeMD(nonEmptyOr(p.Spec.Neck.FretboardWood, "Fretboard wood")),
		FmtMM(p.Spec.Neck.NutWidthMM), FmtMM(p.Spec.Neck.EndWidthMM), p.Spec.Neck.FretCount)

	buf.WriteString("| Truss Rod | Dual-action, adjustable | 1 | [ ] |\n")
	fmt.Fprintf(buf, "| Fretwire | %d frets (%s mm slot depth) | 1 set | [ ] |\n",
		p.Spec.Neck.FretCount, FmtMM(p.Spec.Neck.FretSlotDepthMM))
	fmt.Fprintf(buf, "| Nut | %d-string, %s mm width | 1 | [ ] |\n",
		p.Spec.Strings, FmtMM(p.Spec.Neck.NutWidthMM))
	fmt.Fprintf(buf, "| Bridge | %s, %s mm string spacing | 1 | [ ] |\n",
		escapeMD(nonEmptyOr(p.Spec.Bridge.Type, "Bridge")), FmtMM(p.Spec.Bridge.StringSpacingMM))

	if len(p.Spec.Pickups) > 0 {
		puDesc := make([]string, 0, len(p.Spec.Pickups))
		for _, pu := range p.Spec.Pickups {
			puDesc = append(puDesc, fmt.Sprintf("%s (%s)", escapeMD(pu.Slot), escapeMD(pu.Type)))
		}
		fmt.Fprintf(buf, "| Pickups | %s | %d | [ ] |\n",
			strings.Join(puDesc, ", "), len(p.Spec.Pickups))
	} else {
		buf.WriteString("| Pickups | None specified | 0 | [ ] |\n")
	}

	if len(p.Spec.Knobs) > 0 {
		fmt.Fprintf(buf, "| Pots / Controls | %d potentiometers & knobs | %d | [ ] |\n",
			len(p.Spec.Knobs), len(p.Spec.Knobs))
	} else {
		buf.WriteString("| Pots / Controls | As required | 0 | [ ] |\n")
	}

	if p.Spec.Switch != nil {
		fmt.Fprintf(buf, "| Selector Switch | %s | 1 | [ ] |\n", escapeMD(p.Spec.Switch.Type))
	} else {
		buf.WriteString("| Selector Switch | None | 0 | [ ] |\n")
	}

	if p.Spec.Jack != nil {
		fmt.Fprintf(buf, "| Output Jack | %s (\u00d8%s mm bore) | 1 | [ ] |\n",
			escapeMD(p.Spec.Jack.Type), FmtMM(p.Spec.Jack.DiameterMM))
	} else {
		buf.WriteString("| Output Jack | Standard 1/4 in | 1 | [ ] |\n")
	}

	fmt.Fprintf(buf, "| Tuners | %d-string (%s-handed) | %d | [ ] |\n",
		p.Spec.Strings, escapeMD(nonEmptyOr(p.Spec.Handedness, "right")), p.Spec.Strings)
	if ferruleLayer, ok := p.Layer(plans.LayerStringFerrules); ok && len(ferruleLayer.Holes) > 0 {
		h := ferruleLayer.Holes[0]
		face := nonEmptyOr(effectiveFace(h.Face, ferruleLayer.Face), plans.FaceBack)
		fmt.Fprintf(buf, "| String Ferrules | \u00d8%s x %s mm (%s) | %d | [ ] |\n",
			FmtMM(h.DiameterMM), FmtMM(h.DepthMM), escapeMD(face), len(ferruleLayer.Holes))
	}
	for _, pl := range collectCoverPlates(p) {
		fmt.Fprintf(buf, "| Cover Plate (%s) | %s, %s face, %s mm recess | 1 | [ ] |\n",
			escapeMD(pl.name), pl.dimString(), escapeMD(pl.face), FmtMM(pl.depthMM))
		if pl.screwCount > 0 {
			fmt.Fprintf(buf, "| Cover Plate Screws (%s) | \u00d8%s x %s mm | %d | [ ] |\n",
				escapeMD(pl.name), FmtMM(pl.screwDiaMM), FmtMM(pl.screwLenMM), pl.screwCount)
		}
	}
	fmt.Fprintf(buf, "| Strap Buttons & Hardware | 2x strap buttons, %d neck bolts, screws | 1 set | [ ] |\n\n",
		len(p.Spec.Neck.Pocket.MountingHoles))
}

func writeSetupSheet(buf *bytes.Buffer, p plans.Plan) {
	buf.WriteString("## Luthier Setup Sheet\n\n")
	buf.WriteString("| Setup Parameter | Bench Measurement | Target / Reference |\n")
	buf.WriteString("| --- | --- | --- |\n")
	buf.WriteString("| String Gauge & Tuning | ___ / ___ | Record installed gauge & tuning |\n")
	buf.WriteString("| Neck Relief (at 7th fret) | ___ mm | Measure with capo at 1st & last fret |\n")
	buf.WriteString("| Nut Slot Heights | Bass: ___ mm / Treble: ___ mm | Clearance over 1st fret |\n")
	buf.WriteString("| Action at 12th Fret | Bass: ___ mm / Treble: ___ mm | Top of 12th fret to string bottom |\n")
	fmt.Fprintf(buf, "| String Spacing at Bridge | ___ mm | Spec: %s mm (outer E-to-E) |\n",
		FmtMM(p.Spec.Bridge.StringSpacingMM))

	if len(p.Spec.Pickups) > 0 {
		for _, pu := range p.Spec.Pickups {
			fmt.Fprintf(buf, "| Pickup Height (%s \u2014 %s) | Bass: ___ mm / Treble: ___ mm | Fretted at last fret, string to pole |\n",
				escapeMD(pu.Slot), escapeMD(pu.Type))
		}
	} else {
		buf.WriteString("| Pickup Heights (Neck / Middle / Bridge) | Bass: ___ mm / Treble: ___ mm | Fretted at last fret, string to pole |\n")
	}

	buf.WriteString("| Intonation Offset | ___ mm | Verify 12th-fret harmonic vs fretted pitch |\n")
	if swLayer, ok := p.Layer(plans.LayerSwitchCavity); ok && len(swLayer.Routes) > 0 {
		buf.WriteString("| Wire Channel | ___ | wire channel: drill or route, maker's choice |\n")
	}
	for _, pl := range collectCoverPlates(p) {
		if pl.screwCount > 0 {
			fmt.Fprintf(buf, "| Cover Plate & Screws (%s) | ___ | Verify %s (%s face, %s mm recess) & %s screws seated flush |\n",
				escapeMD(pl.name), pl.dimString(), escapeMD(pl.face), FmtMM(pl.depthMM), pl.screwString())
		} else {
			fmt.Fprintf(buf, "| Cover Plate (%s) | ___ | Verify %s (%s face, %s mm recess) seated flush |\n",
				escapeMD(pl.name), pl.dimString(), escapeMD(pl.face), FmtMM(pl.depthMM))
		}
	}
	buf.WriteString("| Luthier Sign-off | Date: ___________ / Initials: _____ | Final bench inspection |\n")

	if plans.IsFactorySilhouette(p.Spec) {
		buf.WriteString("\n## Trademark & Reference Advisory\n\n")
		buf.WriteString("Dimensions, coordinates, and cavity layouts in this plan are provided for reference only; always verify against physical hardware prior to cutting. Factory body and headstock silhouettes may resemble registered brand trade dress and may be subject to trademark or design-rights restrictions.\n")
	}
}

type coverPlateSpec struct {
	name       string
	face       string
	bounds     plans.Bounds
	isCircular bool
	depthMM    float64
	screwCount int
	screwDiaMM float64
	screwLenMM float64
}

func (c coverPlateSpec) dimString() string {
	if c.isCircular {
		return fmt.Sprintf("\u00d8%s mm", FmtMM(c.bounds.Width()))
	}
	return fmt.Sprintf("%s x %s mm", FmtMM(c.bounds.Width()), FmtMM(c.bounds.Height()))
}

func (c coverPlateSpec) screwString() string {
	if c.screwCount <= 0 {
		return "None"
	}
	return fmt.Sprintf("%d x \u00d8%s x %s mm", c.screwCount, FmtMM(c.screwDiaMM), FmtMM(c.screwLenMM))
}

func writeCoverPlatesSection(buf *bytes.Buffer, plates []coverPlateSpec) {
	buf.WriteString("### Cover Plates & Screws\n\n")
	if len(plates) == 0 {
		buf.WriteString("_No cover plates specified._\n\n")
		return
	}
	buf.WriteString("| Plate | Face | Dimensions | Recess Depth | Mounting Screws |\n")
	buf.WriteString("| --- | --- | --- | ---: | --- |\n")
	for _, pl := range plates {
		fmt.Fprintf(buf, "| %s | %s | %s | %s mm | %s |\n",
			escapeMD(pl.name),
			escapeMD(pl.face),
			pl.dimString(),
			FmtMM(pl.depthMM),
			pl.screwString())
	}
	buf.WriteByte('\n')
}

func collectCoverPlates(p plans.Plan) []coverPlateSpec {
	var plates []coverPlateSpec
	for _, layerName := range []string{plans.LayerBackPlate, plans.LayerControlPlate} {
		layer, ok := p.Layer(layerName)
		if !ok {
			continue
		}
		for _, r := range layer.Routes {
			var matched []plans.Hole
			prefix := r.Name + "-screw-"
			for _, h := range layer.Holes {
				if strings.HasPrefix(h.Name, prefix) {
					matched = append(matched, h)
				}
			}
			if len(matched) == 0 && len(layer.Routes) == 1 {
				matched = layer.Holes
			}
			var dia, length float64
			if len(matched) > 0 {
				dia = matched[0].DiameterMM
				length = matched[0].DepthMM
			}
			b := plans.PolygonBounds(r.Points)
			plates = append(plates, coverPlateSpec{
				name:       r.Name,
				face:       nonEmptyOr(effectiveFace(r.Face, layer.Face), plans.FaceBack),
				bounds:     b,
				isCircular: isCircularPolygon(r.Points, b),
				depthMM:    r.DepthMM,
				screwCount: len(matched),
				screwDiaMM: dia,
				screwLenMM: length,
			})
		}
	}
	return plates
}

func isCircularPolygon(pts []plans.Point, b plans.Bounds) bool {
	if len(pts) < 12 || !b.Valid() || b.Width() <= 0 {
		return false
	}
	c := b.Center()
	minR, maxR := math.Inf(1), 0.0
	for _, pt := range pts {
		r := math.Hypot(pt.X-c.X, pt.Y-c.Y)
		if r < minR {
			minR = r
		}
		if r > maxR {
			maxR = r
		}
	}
	return maxR-minR < 0.05
}

func findLayerRoute(p plans.Plan, layerName, routeName string) (plans.Route, bool) {
	layer, ok := p.Layer(layerName)
	if !ok {
		return plans.Route{}, false
	}
	for _, r := range layer.Routes {
		if r.Name == routeName {
			return r, true
		}
	}
	return plans.Route{}, false
}

func fmtMMAndIn(mm float64) string {
	return fmt.Sprintf("%s mm (%s in)", FmtMM(mm), FmtNum(mm/plans.MMPerInch, 3))
}

func nonEmptyOr(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func escapeMD(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}
