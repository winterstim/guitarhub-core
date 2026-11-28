package plans_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	plans "github.com/winterstim/guitarhub-core/plans"
)

func sampleSpec() plans.Spec {
	raw, err := plans.FromDocumentJSON([]byte(`{
		"version": 1,
		"body": {"shape": "st"},
		"neck": {"scale": 64.77, "nutWidth": 4.28, "endWidth": 5.65, "fretboard": {"frets": 22}},
		"hardware": {"bridge": "tremolo", "pickups": ["humbucker", "single", "single"]}
	}`))
	if err != nil {
		panic(err)
	}
	return raw
}

func TestGenerate_LayersDeterminismAndOffset(t *testing.T) {
	spec := sampleSpec()

	p1, err := plans.Generate(spec, plans.Options{RoutingOffsetMM: 3.175})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	p2, err := plans.Generate(spec, plans.Options{RoutingOffsetMM: 3.175})
	if err != nil {
		t.Fatalf("second Generate failed: %v", err)
	}
	if !reflect.DeepEqual(p1, p2) {
		t.Fatal("Generate is not deterministic")
	}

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
	if len(p1.Layers) != len(wantLayers) {
		t.Fatalf("got %d layers, want %d", len(p1.Layers), len(wantLayers))
	}
	for i, name := range wantLayers {
		if p1.Layers[i].Name != name {
			t.Errorf("layer %d = %q, want %q", i, p1.Layers[i].Name, name)
		}
	}

	outlineLayer, ok := p1.Layer(plans.LayerOutline)
	if !ok || len(outlineLayer.Routes) != 2 {
		t.Fatalf("expected 2 routes (outline + offset) on OUTLINE layer, got %+v", outlineLayer)
	}
	if math.Abs(outlineLayer.Routes[0].DepthMM-45.0) > 1e-9 || !outlineLayer.Routes[0].Through {
		t.Errorf("unexpected outline route depth/through: %+v", outlineLayer.Routes[0])
	}
	if plans.PolygonArea(outlineLayer.Routes[1].Points) <= plans.PolygonArea(outlineLayer.Routes[0].Points) {
		t.Error("expected positive RoutingOffsetMM to expand outline area")
	}

	fretLayer, ok := p1.Layer(plans.LayerFretSlots)
	if !ok || len(fretLayer.Lines) != 23 { // nut + 22 frets
		t.Fatalf("expected 23 lines on FRET_SLOTS, got %+v", fretLayer)
	}
}

func TestGenerate_InsideOutlineValidationAndJackModes_1(t *testing.T) { // 1. Control cavity crossing outline fails with ErrRouteOutsideOutline naming layer and element.
	spec := sampleSpec()
	spec.ControlCavity.Polygon = []plans.Point{
		{-380, 90},
		{-310, 90},
		{-310, 175},
		{-380, 175},
	}
	_, err := plans.Generate(spec, plans.Options{})
	if !errors.Is(err, plans.ErrRouteOutsideOutline) {
		t.Fatalf("expected ErrRouteOutsideOutline for crossing cavity, got %v", err)
	}
	var ve *plans.ValidationError
	if !errors.As(err, &ve) || ve.Layer != plans.LayerControlCavity || ve.Element != "control-cavity" {
		t.Errorf("unexpected ValidationError fields: %+v", ve)
	}
}

func TestGenerate_InsideOutlineValidationAndJackModes_2(t *testing.T) { // 2. Face jack too close to outline edge fails with Layer=HOLES, Element=jack-face.
	spec2 := sampleSpec()
	spec2.Jack = &plans.JackSpec{
		Type:       "face",
		Center:     plans.Point{X: -444, Y: 139},
		DiameterMM: 22.0,
		DepthMM:    35.0,
	}
	_, err := plans.Generate(spec2, plans.Options{})
	if !errors.Is(err, plans.ErrRouteOutsideOutline) {
		t.Fatalf("expected ErrRouteOutsideOutline for edge-sitting face jack, got %v", err)
	}
	var ve2 *plans.ValidationError
	if !errors.As(err, &ve2) || ve2.Layer != plans.LayerHoles || ve2.Element != "jack-face" {
		t.Errorf("unexpected ValidationError for face jack: %+v", ve2)
	}
}

func TestGenerate_InsideOutlineValidationAndJackModes_3(t *testing.T) { // 3. Edge jack on the rim passes and emits outline marker + bore axis lines.
	spec3 := sampleSpec()
	spec3.Jack = &plans.JackSpec{
		Type:       "edge",
		Center:     plans.Point{X: -444, Y: 139},
		DiameterMM: 22.0,
		DepthMM:    35.0,
	}
	p3, err := plans.Generate(spec3, plans.Options{})
	if err != nil {
		t.Fatalf("expected edge jack to pass, got %v", err)
	}
	holesLayer, _ := p3.Layer(plans.LayerHoles)
	foundMarker := false
	for _, h := range holesLayer.Holes {
		if h.Name == "jack-edge-marker" && h.EdgeMarker {
			foundMarker = true
		}
	}
	if !foundMarker {
		t.Error("expected jack-edge-marker hole with EdgeMarker=true")
	}
	if len(holesLayer.Lines) < 2 {
		t.Errorf("expected jack-edge-axis and jack-edge-entry lines on HOLES, got %d", len(holesLayer.Lines))
	}
}

func TestGenerate_InsideOutlineValidationAndJackModes_4(t *testing.T) { // 4. Separate switch cavity violating edge margin fails naming SWITCH_CAVITY.
	spec4 := sampleSpec()
	sep := true
	spec4.Switch = &plans.SwitchSpec{
		Type:           "toggle",
		Center:         plans.Point{X: -140, Y: -125},
		HoleDiameterMM: 12.5,
		DepthMM:        34.0,
		SeparateCavity: &sep,
	}
	_, err := plans.Generate(spec4, plans.Options{})
	if !errors.Is(err, plans.ErrRouteOutsideOutline) {
		t.Fatalf("expected ErrRouteOutsideOutline for close switch cavity, got %v", err)
	}
	var ve4 *plans.ValidationError
	if !errors.As(err, &ve4) || ve4.Layer != plans.LayerSwitchCavity || ve4.Element != "switch-cavity" {
		t.Errorf("unexpected ValidationError for switch cavity: %+v", ve4)
	}
}

func TestGenerate_ControlCavityFollowsLayout(t *testing.T) {
	// Straight row of 2 knobs -> horizontal bounds match straight rounded rect.
	spec := sampleSpec()
	spec.Knobs = []plans.KnobSpec{
		{Name: "vol", Center: plans.Point{X: -320, Y: 70}, HoleDiameterMM: 9.5},
		{Name: "tone", Center: plans.Point{X: -370, Y: 70}, HoleDiameterMM: 9.5},
	}
	spec.Switch = nil
	pStraight, err := plans.Generate(spec, plans.Options{PotClearanceMM: 10})
	if err != nil {
		t.Fatalf("straight row Generate failed: %v", err)
	}
	cavLayer, _ := pStraight.Layer(plans.LayerControlCavity)
	if len(cavLayer.Routes) != 1 {
		t.Fatalf("expected 1 control-cavity route, got %d", len(cavLayer.Routes))
	}
	b := plans.PolygonBounds(cavLayer.Routes[0].Points)
	wantR := 4.75 + 10.0
	if math.Abs(b.Width()-(50.0+2*wantR)) > 0.2 || math.Abs(b.Height()-(2*wantR)) > 0.2 {
		t.Errorf("straight cavity bounds %+v, want ~79.5 x 29.5", b)
	}

	// Slanted row of 2 knobs -> bounds grow along diagonal and cavity stays compact (area << axis-aligned bounding box).
	spec.Knobs[1].Center = plans.Point{X: -360, Y: 105}
	pSlant, err := plans.Generate(spec, plans.Options{PotClearanceMM: 10})
	if err != nil {
		t.Fatalf("slanted row Generate failed: %v", err)
	}
	cavSlant, _ := pSlant.Layer(plans.LayerControlCavity)
	slantPoly := cavSlant.Routes[0].Points
	slantBox := plans.PolygonBounds(slantPoly)
	if plans.PolygonArea(slantPoly) >= 0.75*slantBox.Width()*slantBox.Height() {
		t.Errorf("slanted cavity should hug diagonal rather than filling axis-aligned box: area=%.1f box=%.1f",
			plans.PolygonArea(slantPoly), slantBox.Width()*slantBox.Height())
	}

	// Separated switch creates SWITCH_CAVITY with default 32 mm diameter.
	spec.Switch = &plans.SwitchSpec{
		Type:           "toggle",
		Center:         plans.Point{X: -280, Y: -75},
		HoleDiameterMM: 12.5,
		DepthMM:        30.0,
	}
	pSep, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		t.Fatalf("separated switch Generate failed: %v", err)
	}
	swLayer, _ := pSep.Layer(plans.LayerSwitchCavity)
	if len(swLayer.Routes) != 1 || swLayer.Routes[0].Name != "switch-cavity" {
		t.Fatalf("expected switch-cavity route on SWITCH_CAVITY, got %+v", swLayer.Routes)
	}
	swBounds := plans.PolygonBounds(swLayer.Routes[0].Points)
	if math.Abs(swBounds.Width()-plans.DefaultSwitchCavityMM) > 0.2 {
		t.Errorf("switch cavity diameter = %v, want %v", swBounds.Width(), plans.DefaultSwitchCavityMM)
	}
}

func TestGenerate_WebAndFloorRulesAndBackLayers_1(t *testing.T) { // 1. Control cavity too close to pickup -> fails with ErrRoutesTooClose naming both elements & gap.
	spec := sampleSpec()
	spec.ControlCavity.Access = "front"
	// Place volume knob right next to bridge humbucker edge (Y=39.5) so even minimum pot clearance cannot keep 6 mm web.
	spec.Knobs = []plans.KnobSpec{
		{Name: "volume", Center: plans.Point{X: -297, Y: 44}, HoleDiameterMM: 9.5},
		{Name: "tone", Center: plans.Point{X: -330, Y: 80}, HoleDiameterMM: 9.5},
	}
	spec.Switch = nil
	_, err := plans.Generate(spec, plans.Options{})
	if !errors.Is(err, plans.ErrRoutesTooClose) {
		t.Fatalf("expected ErrRoutesTooClose for cavity too close to pickup, got %v", err)
	}
	var ve *plans.ValidationError
	if !errors.As(err, &ve) || ve.Code != plans.CodeRoutesTooClose {
		t.Fatalf("expected CodeRoutesTooClose, got %+v", ve)
	}
	if ve.Element != "pickup-bridge-humbucker" && ve.OtherElement != "pickup-bridge-humbucker" {
		t.Errorf("expected pickup-bridge-humbucker in error, got %+v", ve)
	}
	if ve.Element != "control-cavity" && ve.OtherElement != "control-cavity" {
		t.Errorf("expected control-cavity in error, got %+v", ve)
	}
}

func TestGenerate_WebAndFloorRulesAndBackLayers_2(t *testing.T) { // 2. Tremolo spring cavity overlapping rear control cavity -> fails with ErrRoutesTooClose.
	specTrem := sampleSpec()
	specTrem.ControlCavity.Access = "rear"
	specTrem.ControlCavity.DepthMM = 10.0
	// Explicit rear control cavity polygon overlapping the neck-ward spring cavity / back plate area.
	specTrem.ControlCavity.Polygon = []plans.Point{
		{-330, 20},
		{-270, 20},
		{-270, 55},
		{-330, 55},
	}
	_, err := plans.Generate(specTrem, plans.Options{})
	if !errors.Is(err, plans.ErrRoutesTooClose) {
		t.Fatalf("expected ErrRoutesTooClose for trem spring cavity vs rear control cavity, got %v", err)
	}
	var ve2 *plans.ValidationError
	if !errors.As(err, &ve2) || ve2.Code != plans.CodeRoutesTooClose {
		t.Fatalf("expected CodeRoutesTooClose, got %+v", ve2)
	}
}

func TestGenerate_WebAndFloorRulesAndBackLayers_3(t *testing.T) { // 3. Cross-face floor too thin: top pocket overlapping rear control cavity past (thickness - FloorMM).
	specFloor := sampleSpec()
	specFloor.Bridge = plans.BridgeSpec{
		Type:            "hardtail",
		Center:          plans.Point{X: -342.7, Y: 0},
		LengthMM:        39.0,
		WidthMM:         73.0,
		RouteDepthMM:    0,
		StringSpacingMM: 52.5,
	}
	specFloor.ControlCavity.Access = "rear"
	specFloor.ControlCavity.DepthMM = 25.0 // top pickup is 22 mm; 45 - 22 - 25 = -2 mm < 5 mm floor!
	specFloor.ControlCavity.Polygon = []plans.Point{
		{-315, -20},
		{-280, -20},
		{-280, 20},
		{-315, 20},
	}
	_, err := plans.Generate(specFloor, plans.Options{})
	if !errors.Is(err, plans.ErrRoutesTooClose) {
		t.Fatalf("expected ErrRoutesTooClose for thin cross-face floor, got %v", err)
	}
}

func TestGenerate_WebAndFloorRulesAndBackLayers_4(t *testing.T) { // 4. Tremolo generates TREM_BLOCK_ROUTE (through), TREM_SPRING_CAVITY (back + 2 claw holes), BACK_PLATE (back) + 6 screws.
	pTrem, err := plans.Generate(sampleSpec(), plans.Options{})
	if err != nil {
		t.Fatalf("standard tremolo Generate failed: %v", err)
	}
	if l, ok := pTrem.Layer(plans.LayerTremBlockRoute); !ok || len(l.Routes) != 1 || !l.Routes[0].Through {
		t.Errorf("expected through route on TREM_BLOCK_ROUTE, got %+v", l)
	}
	if l, ok := pTrem.Layer(plans.LayerTremSpringCavity); !ok || len(l.Routes) != 1 || l.Routes[0].Face != plans.FaceBack || len(l.Holes) != 2 {
		t.Errorf("expected 1 back route and 2 claw holes on TREM_SPRING_CAVITY, got %+v", l)
	}
	if l, ok := pTrem.Layer(plans.LayerBackPlate); !ok || len(l.Routes) != 1 || len(l.Holes) != 6 {
		t.Errorf("expected 1 route and 6 screws on BACK_PLATE, got %+v", l)
	}
}

func TestGenerate_WebAndFloorRulesAndBackLayers_5(t *testing.T) { // 5. String-through hardtail generates STRING_FERRULE holes on back and zero tremolo cavities.
	specHT := sampleSpec()
	specHT.Bridge = plans.BridgeSpec{
		Type:            "hardtail",
		Center:          plans.Point{X: -342.7, Y: 0},
		LengthMM:        39.0,
		WidthMM:         73.0,
		RouteDepthMM:    0,
		StringSpacingMM: 52.5,
		StringThrough:   true,
	}
	pHT, err := plans.Generate(specHT, plans.Options{})
	if err != nil {
		t.Fatalf("hardtail string-through Generate failed: %v", err)
	}
	if l, ok := pHT.Layer(plans.LayerTremSpringCavity); !ok || len(l.Routes) != 0 {
		t.Errorf("hardtail should have no TREM_SPRING_CAVITY routes, got %+v", l)
	}
	if l, ok := pHT.Layer(plans.LayerStringFerrules); !ok || len(l.Holes) != 6 || l.Holes[0].Face != plans.FaceBack {
		t.Errorf("hardtail string-through expected 6 back ferrule holes, got %+v", l)
	}
}

func TestGenerate_RejectsInvalidOutlines(t *testing.T) {
	spec := sampleSpec()
	spec.Body.Outline = []plans.Point{
		{-600, -200},
		{-20, 200},
		{-20, -200},
		{-600, 200},
	}
	if _, err := plans.Generate(spec, plans.Options{}); !errors.Is(err, plans.ErrOutlineSelfIntersects) {
		t.Errorf("expected ErrOutlineSelfIntersects, got %v", err)
	}

	spec2 := sampleSpec()
	spec2.Body.Outline = []plans.Point{
		{-600, -200},
		{-20, -200},
		{-20, 200},
		{-330, 90},
		{-600, 200},
	}
	if _, err := plans.Generate(spec2, plans.Options{}); !errors.Is(err, plans.ErrOutlineEntersHardware) {
		t.Errorf("expected ErrOutlineEntersHardware, got %v", err)
	}
}

func TestTremoloSpringCavityDirectionAndClawHoles(t *testing.T) {
	bridgeTypes := []string{"vintage_trem", "trem_2point", "floyd_rose_recessed"}
	for _, bt := range bridgeTypes {
		t.Run(bt, func(t *testing.T) { checkTremoloCavity(t, bt) })
	}
}

func checkTremoloCavity(t *testing.T, bt string) {
	t.Helper()

	spec := sampleSpec()
	spec.Bridge.Type = bt
	if bt == "floyd_rose_recessed" {
		spec.Bridge.TremBlockLengthMM = 37.0
	}
	plan, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		t.Fatalf("Generate(%s) failed: %v", bt, err)
	}

	neckLayer, _ := plan.Layer(plans.LayerNeckPocket)
	blockLayer, _ := plan.Layer(plans.LayerTremBlockRoute)
	springLayer, _ := plan.Layer(plans.LayerTremSpringCavity)
	plateLayer, _ := plan.Layer(plans.LayerBackPlate)

	neckB := plans.PolygonBounds(neckLayer.Routes[0].Points)
	blockB := plans.PolygonBounds(blockLayer.Routes[0].Points)
	springB := plans.PolygonBounds(springLayer.Routes[0].Points)
	plateB := plans.PolygonBounds(plateLayer.Routes[0].Points)

	// Spring cavity must extend from the block toward the neck (+X), lying between block and neck pocket.
	if springB.Center().X <= blockB.Center().X {
		t.Errorf("spring cavity center X %.2f must lie neck-ward (+X) of block center X %.2f", springB.Center().X, blockB.Center().X)
	}
	if springB.MaxX >= neckB.MinX {
		t.Errorf("spring cavity MaxX %.2f must stay tail-ward (-X) of neck pocket MinX %.2f", springB.MaxX, neckB.MinX)
	}
	if springB.MinX > blockB.MaxX || springB.MaxX <= blockB.MaxX {
		t.Errorf("spring cavity [%.2f..%.2f] should start at block route [%.2f..%.2f] and extend +X",
			springB.MinX, springB.MaxX, blockB.MinX, blockB.MaxX)
	}

	// Back plate must follow the spring cavity toward the neck and enclose both block and cavity.
	if plateB.Center().X != springB.Center().X || plateB.MinX > blockB.MinX || plateB.MaxX < springB.MaxX {
		t.Errorf("back plate [%.2f..%.2f] center %.2f should follow spring cavity [%.2f..%.2f] center %.2f",
			plateB.MinX, plateB.MaxX, plateB.Center().X, springB.MinX, springB.MaxX, springB.Center().X)
	}

	checkClawHoles(t, springLayer, springB)

	if bt == "floyd_rose_recessed" {
		if len(springLayer.Routes) != 2 || springLayer.Routes[1].Name != "trem-block-pocket" {
			t.Errorf("floyd_rose_recessed expected stepped trem-block-pocket route, got %+v", springLayer.Routes)
		}
	}
}

func checkClawHoles(t *testing.T, springLayer *plans.Layer, springB plans.Bounds) {
	t.Helper()
	// 2 claw screw holes must sit at the neck (+X) end of the spring cavity on FaceBack.
	if len(springLayer.Holes) != 2 {
		t.Fatalf("expected 2 claw screw holes, got %d", len(springLayer.Holes))
	}
	for _, h := range springLayer.Holes {
		if h.Face != plans.FaceBack {
			t.Errorf("claw screw %s Face = %q, want %q", h.Name, h.Face, plans.FaceBack)
		}
		if math.Abs(h.Center.X-springB.MaxX) > 1e-6 {
			t.Errorf("claw screw %s X = %.2f, want neck-end wall %.2f", h.Name, h.Center.X, springB.MaxX)
		}
	}
}

func TestFrontRoutedControlsOmittedFromBackView(t *testing.T) {
	plan, err := plans.Generate(sampleSpec(), plans.Options{})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	holesLayer, _ := plan.Layer(plans.LayerHoles)
	for _, h := range holesLayer.Holes {
		if len(h.Name) >= 5 && h.Name[:5] == "knob-" {
			if h.Through || h.Face == plans.FaceBack || h.DepthMM != 0 {
				t.Errorf("front-routed pot hole %q must not pierce body: %+v", h.Name, h)
			}
		}
	}
	cavLayer, _ := plan.Layer(plans.LayerControlCavity)
	if cavLayer.Face != plans.FaceTop || len(cavLayer.Routes) == 0 {
		t.Errorf("expected front CONTROL_CAVITY on top face, got %+v", cavLayer)
	}
	ctrlPlate, _ := plan.Layer(plans.LayerControlPlate)
	if len(ctrlPlate.Routes) != 0 || len(ctrlPlate.Holes) != 0 {
		t.Errorf("front-routed plan should have no CONTROL_PLATE routes/holes, got %+v", ctrlPlate)
	}
}

func TestDatumOptions(t *testing.T) {
	spec := sampleSpec()

	defPlan, err := plans.Generate(spec, plans.Options{})
	if err != nil {
		t.Fatalf("default Generate failed: %v", err)
	}
	if defPlan.Datum != plans.DatumCenterlineBridge {
		t.Errorf("default Datum = %q, want %q", defPlan.Datum, plans.DatumCenterlineBridge)
	}

	wantBridgeOrigin := plans.Point{X: defPlan.Spec.Bridge.Center.X, Y: 0}
	wantNutOrigin := plans.Point{X: (defPlan.Fretboard.NutBass.X + defPlan.Fretboard.NutTreble.X) / 2.0, Y: 0}
	wantPocketOrigin := defPlan.Spec.Neck.Pocket.Center

	cases := []struct {
		datum      string
		wantOrigin plans.Point
	}{
		{plans.DatumCenterlineBridge, wantBridgeOrigin},
		{plans.DatumCenterlineNut, wantNutOrigin},
		{plans.DatumNeckPocket, wantPocketOrigin},
	}

	for _, tc := range cases {
		checkDatumPlan(t, spec, tc.datum, tc.wantOrigin)
	}

	_, err = plans.Generate(spec, plans.Options{Datum: "bad-datum"})
	if !errors.Is(err, plans.ErrInvalidSpec) {
		t.Fatalf("expected ErrInvalidSpec for invalid datum, got %v", err)
	}
	var ve *plans.ValidationError
	if !errors.As(err, &ve) || ve.Code != plans.CodeInvalidSpec || ve.Element != "Options.Datum" {
		t.Errorf("unexpected ValidationError for invalid datum: %+v", ve)
	}
}

func checkDatumPlan(t *testing.T, spec plans.Spec, datum string, wantOrigin plans.Point) {
	t.Helper()

	p, err := plans.Generate(spec, plans.Options{Datum: datum})
	if err != nil {
		t.Fatalf("Generate(Datum=%q) failed: %v", datum, err)
	}
	if p.Datum != datum {
		t.Errorf("Plan.Datum = %q, want %q", p.Datum, datum)
	}
	if math.Abs(p.DatumOrigin.X-wantOrigin.X) > 1e-9 || math.Abs(p.DatumOrigin.Y-wantOrigin.Y) > 1e-9 {
		t.Errorf("DatumOrigin(%q) = %+v, want %+v", datum, p.DatumOrigin, wantOrigin)
	}

	datumLayer, ok := p.Layer(plans.LayerDatum)
	if !ok {
		t.Fatalf("missing DATUM layer for %q", datum)
	}
	checkDatumLayer(t, datumLayer, wantOrigin)
}

func checkDatumLayer(t *testing.T, datumLayer *plans.Layer, wantOrigin plans.Point) {
	t.Helper()
	if datumLayer.Face != plans.FaceTop || datumLayer.DepthMM != 0 {
		t.Errorf("DATUM layer Face/Depth = %q/%.2f, want top/0", datumLayer.Face, datumLayer.DepthMM)
	}
	if len(datumLayer.Lines) != 2 || len(datumLayer.Holes) != 1 {
		t.Fatalf("DATUM layer expected 2 cross lines and 1 origin circle, got %d lines, %d holes", len(datumLayer.Lines), len(datumLayer.Holes))
	}
	h := datumLayer.Holes[0]
	if h.Name != "datum-origin" || math.Abs(h.DiameterMM-4.0) > 1e-9 || h.DepthMM != 0 || h.Face != plans.FaceTop {
		t.Errorf("unexpected datum-origin hole: %+v", h)
	}
	if math.Abs(h.Center.X-wantOrigin.X) > 1e-9 || math.Abs(h.Center.Y-wantOrigin.Y) > 1e-9 {
		t.Errorf("datum-origin center = %+v, want %+v", h.Center, wantOrigin)
	}
}
