package plans

import (
	"fmt"
	"strings"
)

func fmtWarnMM(v float64) string {
	s := fmt.Sprintf("%.3f", v)
	if len(s) > 0 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	return s
}

func collectPlanWarnings(s Spec, layers []Layer, outline []Point, bitDiameterMM float64) []Warning {
	var out []Warning
	add := func(code, cat, elem, msg string) {
		out = append(out, Warning{Code: code, Category: cat, Element: elem, Msg: msg})
	}

	warnBodyAndNeck(s, add)
	warnPickupClearance(s, bitDiameterMM, add)
	warnControlCeiling(s, add)
	warnBackPlates(s, layers, outline, add)
	warnHardware(s, add)

	return out
}

func warnBodyAndNeck(s Spec, add func(string, string, string, string)) {
	// Floyd Rose stock block clearance < 3.0 mm.
	if s.Bridge.Type == bridgeFloydRoseRecessed {
		blockLen := s.Bridge.TremBlockLengthMM
		if blockLen <= 0 {
			blockLen = 37.0
		}
		if clr := s.Body.ThicknessMM - blockLen; clr > 0 && clr < 3.0 {
			add("floyd_block_clearance", "inference", routeTremBlock,
				fmt.Sprintf("trem-block-route rear clearance %.2f mm is below the 3.00 mm recommended limit; increase Body.ThicknessMM or use a shorter block.", clr))
		}
	}

	// Rounded neck heel in squared pocket.
	if s.Neck.HeelShape == heelRounded && s.Neck.Pocket.HeelShape == heelSquared {
		add("rounded_heel_in_squared_pocket", "geometry", DatumNeckPocket,
			fmt.Sprintf("neck-pocket squared T-style corners leave ~%.2f mm corner gaps against a rounded heel (0.00 mm gap limit); match heel shapes or hide with a 22-fret overhang.", s.Neck.Pocket.CornerRadiusMM))
	}
}

func warnPickupClearance(s Spec, bitDiameterMM float64, add func(string, string, string, string)) {
	// Pickup depth, direct-mount, and corner radius vs opts.BitDiameterMM.
	bitR := bitDiameterMM / 2
	checkCorner := func(elem string, cornerRadiusMM float64) {
		if cornerRadiusMM > 0 && cornerRadiusMM < bitR-1e-6 {
			add("corner_radius_vs_bit", "geometry", elem,
				fmt.Sprintf("%s inside corner radius %.2f mm is below the %s mm radius limit of the %s mm router bit; pre-drill corners or use a <= %s mm bit.",
					elem, cornerRadiusMM, fmtWarnMM(bitR), fmtWarnMM(bitDiameterMM), fmtWarnMM(cornerRadiusMM*2)))
		}
	}
	for _, pu := range s.Pickups {
		elem := fmt.Sprintf("pickup-%s-%s", pu.Slot, pu.Type)
		if pu.Type == pickupSingle && pu.DepthMM < 19.05 {
			add("vintage_shallow_pickup", "hardware", elem,
				fmt.Sprintf("%s depth %.2f mm is below the 19.05 mm modern single-coil limit; check taller pickups and mounting screw length.", elem, pu.DepthMM))
		}
		if pu.MountType == "direct" {
			if strings.HasPrefix(strings.ToLower(pu.Type), "p90") {
				remFloor := s.Body.ThicknessMM - pu.DepthMM
				add("direct_mount_pickup", "hardware", elem,
					fmt.Sprintf("%s direct-mount center screws bear on %.2f mm remaining floor (0.00 mm pierce limit); verify screw length does not pierce the back.", elem, remFloor))
			} else {
				add("direct_mount_pickup", "hardware", elem,
					fmt.Sprintf("%s direct wood mount (%.2f mm depth, 19.05 mm standard height baseline) cannot adjust via guard screws; fit foam or wood shims as needed.", elem, pu.DepthMM))
			}
		}
		checkCorner(elem, pu.CornerRadiusMM)
	}

	// Check corner radius on neck pocket, explicit rectangular control cavity, and non-tremolo bridge pockets.
	checkCorner(DatumNeckPocket, s.Neck.Pocket.CornerRadiusMM)
	if len(s.ControlCavity.Polygon) == 0 && len(s.Knobs) == 0 && s.ControlCavity.LengthMM > 0 {
		checkCorner(routeControlCavity, s.ControlCavity.CornerRadiusMM)
	}
	if !isTremoloBridge(s.Bridge.Type) && s.Bridge.RouteDepthMM > 0 {
		checkCorner("bridge-"+s.Bridge.Type, s.Bridge.CornerRadiusMM)
	}
}

func warnControlCeiling(s Spec, add func(string, string, string, string)) {
	// pot ceiling >= 9.53 mm without long-shaft pots.
	if s.ControlCavity.Access == accessRear && s.ControlCavity.DepthMM > 0 {
		ceiling := s.Body.ThicknessMM - s.ControlCavity.DepthMM
		if ceiling >= 9.53 && s.ControlCavity.PotType != "long_shaft" {
			add("control_ceiling_thick_for_pot", "inference", routeControlCavity,
				fmt.Sprintf("control-cavity wood ceiling %.2f mm meets or exceeds the 9.53 mm pot-thread limit; specify PotType \"long_shaft\" or counterbore pot seats.", ceiling))
		}
		minSafe := 4.76
		maxSafe := 6.35
		if s.Style == "sg" {
			minSafe = 4.0
		} else if s.ControlCavity.CarvedTop {
			minSafe = 1.59
		}
		if ceiling < minSafe || ceiling > maxSafe {
			add("control_ceiling_band", "geometry", routeControlCavity,
				fmt.Sprintf("control-cavity wood ceiling %.2f mm is outside the %.2f..%.2f mm structural limit; adjust ControlCavity.DepthMM or Body.ThicknessMM.", ceiling, minSafe, maxSafe))
		}
	}

	// Thin T-style blank < 42 mm.
	if (s.Body.Shape == "te" || s.Style == "t") && s.Body.ThicknessMM < 42.0 {
		add("thin_t_blank", "geometry", "body-outline",
			fmt.Sprintf("body-outline thickness %.2f mm is below the 42.00 mm T-style limit; add a 5-8 mm top cap to a thin 35 mm blank.", s.Body.ThicknessMM))
	}
}

func warnBackPlates(s Spec, layers []Layer, outline []Point, add func(string, string, string, string)) {
	// Back roundover vs control plate rabbet.
	if s.ControlCavity.Access != accessRear {
		return
	}

	if s.ControlCavity.CoverMaterial == "wood" && s.ControlCavity.CoverThicknessMM > 0 && s.ControlCavity.CoverThicknessMM < 3.18 {
		add("cover_plate_rabbet", "hardware", routeControlPlate,
			fmt.Sprintf("control-plate wooden cover %.2f mm is below the 3.18 mm minimum thickness limit; thicken CoverThicknessMM to at least 3.18 mm.", s.ControlCavity.CoverThicknessMM))
	}
	if s.ControlCavity.CoverThicknessMM > 0 && s.ControlCavity.RabbetDepthMM > 0 &&
		s.ControlCavity.RabbetDepthMM < s.ControlCavity.CoverThicknessMM+0.75 {
		extra := s.ControlCavity.RabbetDepthMM - s.ControlCavity.CoverThicknessMM
		add("cover_plate_rabbet", "hardware", routeControlPlate,
			fmt.Sprintf("control-plate rabbet %.2f mm adds %.2f mm over %.2f mm cover, below the 0.79 mm finish-allowance limit; deepen RabbetDepthMM by 0.79 mm.",
				s.ControlCavity.RabbetDepthMM, extra, s.ControlCavity.CoverThicknessMM))
	}
	warnRoundover(s, layers, outline, add)
}

func warnRoundover(s Spec, layers []Layer, outline []Point, add func(string, string, string, string)) {
	if s.Body.BackRoundoverMM > 0 {
		for _, l := range layers {
			if l.Name == LayerControlPlate || l.Name == LayerBackPlate {
				for _, r := range l.Routes {
					limit := s.Body.BackRoundoverMM + 1.0
					if in, clr := PolygonClearanceToOutline(r.Points, outline); in && clr < limit {
						add("back_roundover_rabbet", "inference", r.Name,
							fmt.Sprintf("%s outline clearance %.2f mm is below the %.2f mm back-roundover margin limit; inset the plate or reduce BackRoundoverMM.", r.Name, clr, limit))
					}
				}
			}
		}
	}
}

func warnHardware(s Spec, add func(string, string, string, string)) {
	// Stud/post spacing brand variance.
	switch s.Bridge.Type {
	case bridgeTuneOMatic:
		add("stud_spacing_variance", "hardware", "bridge-tune-o-matic",
			"bridge-tune-o-matic post span ranges 73.82..73.99 mm (0.17 mm brand-variance limit); measure physical hardware and 6-32 vs M4 x 0.7 threads before drilling.")
	case bridgeFloydRoseRecessed, "floyd_rose_non_recessed":
		add("stud_spacing_variance", "hardware", "bridge-"+s.Bridge.Type,
			fmt.Sprintf("bridge-%s stud span ranges 73.99..74.61 mm (0.62 mm brand-variance limit); measure physical Floyd Rose studs before drilling.", s.Bridge.Type))
	case "trem_2point":
		add("stud_spacing_variance", "hardware", "bridge-trem_2point",
			"bridge-trem_2point stud span ranges 54.50..55.90 mm (1.40 mm brand-variance limit); measure physical 2-point tremolo studs before drilling.")
	}

	// Oversize fret tang in narrow slot.
	if s.Neck.FretSlotWidthMM > 0 && s.Neck.FretTangWidthMM > s.Neck.FretSlotWidthMM {
		add("fret_tang_oversize", "hardware", "fret-1",
			fmt.Sprintf("fret-1 tang width %.2f mm exceeds the %.2f mm slot-kerf limit; test-fit fretwire or widen slots to prevent backbow.", s.Neck.FretTangWidthMM, s.Neck.FretSlotWidthMM))
	}

	// Fretboard overhang gap on 22-fret rear-routed S/T-style.
	if s.ControlCavity.Access == accessRear && s.Neck.FretCount == 22 && s.Neck.Pocket.DepthMM < 18.0 &&
		(s.Body.Shape == "st" || s.Body.Shape == "te" || s.Style == "s" || s.Style == "t") {
		add("fretboard_overhang_gap", "geometry", DatumNeckPocket,
			fmt.Sprintf("neck-pocket depth %.2f mm is below the 18.00 mm rear-rout overhang limit on 22-fret S/T bodies; deepen Pocket.DepthMM to 18.29 mm (720 Mod).", s.Neck.Pocket.DepthMM))
	}

	// Neutral trademark & reference advisory on factory silhouettes.
	if IsFactorySilhouette(s) {
		add("trademark_advisory", "trademark", "body-outline",
			"Body outline is close to a well-known factory shape; check trademark and trade-dress rules before selling guitars built from it.")
	}
}
