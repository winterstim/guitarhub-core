package plans

import (
	"fmt"
	"math"
	"strings"
)

func validateSpecParams(s Spec) error {
	if err := validateBasicSpec(s); err != nil {
		return err
	}
	return validateSpecHardware(s)
}

func validateBasicSpec(s Spec) error {
	fail := func(msg string, a ...any) error {
		return &ValidationError{
			Code:      CodeInvalidSpec,
			BodyShape: s.Body.Shape,
			Msg:       fmt.Sprintf(msg, a...),
			Err:       ErrInvalidSpec,
		}
	}
	if s.Handedness != handednessRight && s.Handedness != "left" {
		return fail("Spec.Handedness %q is outside right/left allowed values; set Handedness to \"right\" or \"left\".", s.Handedness)
	}
	if s.Strings < 4 || s.Strings > 12 {
		return fail("Spec.Strings count %d is outside the 4..12 string limit; set Strings between 4 and 12.", s.Strings)
	}
	if s.Body.OutlineMode != outlineSpline && s.Body.OutlineMode != "polygon" {
		return fail("Body.OutlineMode %q is outside spline/polygon allowed modes; set OutlineMode to \"spline\" or \"polygon\".", s.Body.OutlineMode)
	}
	if math.IsNaN(s.Body.ThicknessMM) || math.IsInf(s.Body.ThicknessMM, 0) || s.Body.ThicknessMM < 20 || s.Body.ThicknessMM > 100 {
		return fail("Body.ThicknessMM %.2f mm is outside the 20.00..100.00 mm limit; set ThicknessMM within 20..100 mm.", s.Body.ThicknessMM)
	}
	return validateDimensions(s)
}

func validateDimensions(s Spec) error {
	fail := func(msg string, a ...any) error {
		return &ValidationError{
			Code:      CodeInvalidSpec,
			BodyShape: s.Body.Shape,
			Msg:       fmt.Sprintf(msg, a...),
			Err:       ErrInvalidSpec,
		}
	}
	if s.Neck.Pocket.LengthMM <= 0 || s.Neck.Pocket.WidthMM <= 0 {
		return fail("neck-pocket size %.2f x %.2f mm is at or below the 0.00 mm minimum limit; set positive LengthMM and WidthMM.", s.Neck.Pocket.LengthMM, s.Neck.Pocket.WidthMM)
	}
	if s.Neck.Pocket.DepthMM <= 0 || s.Neck.Pocket.DepthMM > s.Body.ThicknessMM {
		return fail("neck-pocket depth %.2f mm is outside the 0.00..%.2f mm body-thickness limit; set DepthMM within (0..ThicknessMM].", s.Neck.Pocket.DepthMM, s.Body.ThicknessMM)
	}
	if s.Bridge.RouteDepthMM < 0 || s.Bridge.RouteDepthMM > s.Body.ThicknessMM {
		return fail("bridge-%s route depth %.2f mm is outside the 0.00..%.2f mm body-thickness limit; set RouteDepthMM within 0..ThicknessMM.", s.Bridge.Type, s.Bridge.RouteDepthMM, s.Body.ThicknessMM)
	}
	return nil
}

func validateSpecHardware(s Spec) error {
	fail := func(msg string, a ...any) error {
		return &ValidationError{
			Code:      CodeInvalidSpec,
			BodyShape: s.Body.Shape,
			Msg:       fmt.Sprintf(msg, a...),
			Err:       ErrInvalidSpec,
		}
	}
	for i, pu := range s.Pickups {
		if pu.LengthMM <= 0 || pu.WidthMM <= 0 {
			return fail("pickup %d (%s) size %.2f x %.2f mm is at or below the 0.00 mm minimum limit; set positive LengthMM and WidthMM.", i+1, pu.Slot, pu.LengthMM, pu.WidthMM)
		}
		if pu.DepthMM <= 0 || pu.DepthMM > s.Body.ThicknessMM {
			return fail("pickup-%s-%s depth %.2f mm is outside the 0.00..%.2f mm body-thickness limit; set DepthMM within (0..ThicknessMM].", pu.Slot, pu.Type, pu.DepthMM, s.Body.ThicknessMM)
		}
	}
	if s.ControlCavity.Access != accessFront && s.ControlCavity.Access != accessRear {
		return fail("control-cavity access %q is outside front/rear allowed modes; set Access to \"front\" or \"rear\".", s.ControlCavity.Access)
	}
	if s.ControlCavity.DepthMM < 0 || s.ControlCavity.DepthMM > s.Body.ThicknessMM {
		return fail("control-cavity depth %.2f mm is outside the 0.00..%.2f mm body-thickness limit; set DepthMM within 0..ThicknessMM.", s.ControlCavity.DepthMM, s.Body.ThicknessMM)
	}
	if s.Jack != nil && s.Jack.Type != jackFace && s.Jack.Type != jackEdge {
		return fail("jack type %q is outside face/edge allowed modes; set Jack.Type to \"face\" or \"edge\".", s.Jack.Type)
	}
	return nil
}

func minRequiredPickupDepth(pu PickupSpec) float64 {
	if pu.HeightMM > 0 {
		return pu.HeightMM
	}
	switch pu.Type {
	case "p90_stack":
		return 24.13 // Seymour Duncan P90 Stack 0.95"
	case "charlie_christian":
		return 23.5 // Lollar Charlie Christian .925"
	case "humbucker_jj_neck":
		return 23.4 // JJ's neck humbucker
	case "humbucker_jj_bridge":
		return 22.4 // JJ's bridge humbucker
	case "p90_kinman":
		return 21.0 // Kinman noiseless P90 min
	case pickupSingle:
		return 15.9 // vintage S-style 5/8" (15.9..19.04 emits shallow warning)
	default:
		return 19.05 // Warmoth modern 3/4" standard
	}
}

func validateStandardsHardErrors(s Spec, fb FretboardLayout) error {
	if err := validateBridgeAndPickup(s); err != nil {
		return err
	}
	if err := validateNeckFit(s); err != nil {
		return err
	}
	if err := validatePickguardClearance(s); err != nil {
		return err
	}
	if err := validateHardwareFit(s); err != nil {
		return err
	}
	if err := validateFretDrift(s, fb); err != nil {
		return err
	}
	return nil
}

func validateBridgeAndPickup(s Spec) error {
	// 1. Insufficient body thickness for recessed Floyd Rose.
	if s.Bridge.Type == bridgeFloydRoseRecessed {
		if s.Body.ThicknessMM < 40.0 {
			return &ValidationError{
				Code:      CodeFloydBodyTooThin,
				Layer:     LayerBridge,
				Element:   "bridge-floyd_rose_recessed",
				BodyShape: s.Body.Shape,
				GapMM:     s.Body.ThicknessMM,
				Msg:       fmt.Sprintf("bridge-floyd_rose_recessed body thickness %.2f mm is below the 40.00 mm minimum limit; increase Body.ThicknessMM to at least 40.00 mm.", s.Body.ThicknessMM),
				Err:       ErrFloydBodyTooThin,
			}
		}
		blockLen := s.Bridge.TremBlockLengthMM
		if blockLen <= 0 {
			blockLen = 37.0
		}
		if s.Body.ThicknessMM-blockLen <= 0 {
			return &ValidationError{
				Code:      CodeFloydBodyTooThin,
				Layer:     LayerTremBlockRoute,
				Element:   routeTremBlock,
				BodyShape: s.Body.Shape,
				GapMM:     s.Body.ThicknessMM - blockLen,
				Msg:       fmt.Sprintf("trem-block-route %.2f mm Floyd Rose block leaves %.2f mm clearance on %.2f mm body (above 0.00 mm limit required); use a thicker body or shorter block.", blockLen, s.Body.ThicknessMM-blockLen, s.Body.ThicknessMM),
				Err:       ErrFloydBodyTooThin,
			}
		}
	}

	// 3. Pickup cavity shallower than selected pickup.
	for _, pu := range s.Pickups {
		req := minRequiredPickupDepth(pu)
		if pu.DepthMM < req-1e-6 {
			return &ValidationError{
				Code:      CodePickupTooShallow,
				Layer:     LayerPickupRoutes,
				Element:   fmt.Sprintf("pickup-%s-%s", pu.Slot, pu.Type),
				BodyShape: s.Body.Shape,
				GapMM:     pu.DepthMM - req,
				Msg: fmt.Sprintf("pickup-%s-%s cavity depth %.2f mm is below the %.2f mm minimum depth limit; increase DepthMM to at least %.2f mm.",
					pu.Slot, pu.Type, pu.DepthMM, req, req),
				Err: ErrPickupTooShallow,
			}
		}
	}

	return nil
}

func validateNeckFit(s Spec) error {
	// 4. Incompatible neck heel and pocket geometry.
	if s.Neck.HeelShape == heelSquared && s.Neck.Pocket.HeelShape == heelRounded {
		return &ValidationError{
			Code:      CodeIncompatibleNeckHeel,
			Layer:     LayerNeckPocket,
			Element:   DatumNeckPocket,
			BodyShape: s.Body.Shape,
			Msg:       "neck-pocket rounded heel profile provides 0.00 mm corner fit for a squared neck heel (matching heel radius required); change Pocket.HeelShape to squared or Neck.HeelShape to rounded.",
			Err:       ErrIncompatibleNeckHeel,
		}
	}

	// 5. Scale-length / body-bridge scale mismatch.
	if s.Neck.BodyScaleMM > 0 && !s.Neck.ConversionNeck {
		if diff := math.Abs(s.Neck.Scale.CenterScaleMM() - s.Neck.BodyScaleMM); diff > 1.0 {
			return &ValidationError{
				Code:      CodeScaleMismatch,
				Layer:     LayerFretSlots,
				Element:   "fretboard-outline",
				BodyShape: s.Body.Shape,
				GapMM:     diff,
				Msg: fmt.Sprintf("fretboard-outline scale %.2f mm differs from body bridge scale %.2f mm by %.2f mm, exceeding the 1.00 mm limit; match scales or set ConversionNeck.",
					s.Neck.Scale.CenterScaleMM(), s.Neck.BodyScaleMM, diff),
				Err: ErrScaleMismatch,
			}
		}
	}

	return nil
}

func validatePickguardClearance(s Spec) error {
	// 6. Pickguard bridge P90 vs. Volume 1 pot collision.
	if s.Body.Shape == "st" || s.Body.Shape == "te" || s.Style == "s" || s.Style == "t" {
		hasBridgeP90Pickguard := hasPickguardBridgeP90(s.Pickups)
		if hasBridgeP90Pickguard {
			for _, k := range s.Knobs {
				kn := strings.ToLower(k.Name)
				if kn == controlVolume || kn == "volume1" || kn == "volume-1" || kn == "vol1" {
					return &ValidationError{
						Code:      CodePickguardP90VolCollision,
						Layer:     LayerHoles,
						Element:   "knob-" + k.Name,
						BodyShape: s.Body.Shape,
						Msg:       fmt.Sprintf("knob-%s (%.2f mm bore) collides with pickguard bridge P90 cutout (0 pots permitted in Volume 1 limit on S/T layout); remove Volume 1 pot or use a non-P90 bridge pickup.", k.Name, k.HoleDiameterMM),
						Err:       ErrPickguardP90VolCollision,
					}
				}
			}
		}
	}

	return nil
}

func validateHardwareFit(s Spec) error {
	// 7. Short-shaft pot incompatible with rear-routed wood cavity.
	if s.ControlCavity.Access == accessRear && s.ControlCavity.PotType == "short_shaft" {
		ceiling := s.Body.ThicknessMM - s.ControlCavity.DepthMM
		return &ValidationError{
			Code:      CodePotShaftTooShort,
			Layer:     LayerControlCavity,
			Element:   routeControlCavity,
			BodyShape: s.Body.Shape,
			Msg:       fmt.Sprintf("control-cavity rear wood ceiling %.2f mm exceeds the 0.00 mm limit for short_shaft pickguard pots; switch PotType to standard or long_shaft or use front access.", ceiling),
			Err:       ErrPotShaftTooShort,
		}
	}

	// 8. Missing neck-angle specification on high-deck bridges.
	if s.Bridge.Type == bridgeTuneOMatic || s.Bridge.Type == "floyd_rose_non_recessed" {
		if s.Neck.Pocket.AngleDeg <= 0 && !s.Neck.Pocket.ShimOrBreakAngle {
			return &ValidationError{
				Code:      CodeMissingNeckAngle,
				Layer:     LayerNeckPocket,
				Element:   DatumNeckPocket,
				BodyShape: s.Body.Shape,
				Msg:       fmt.Sprintf("neck-pocket angle %.2f deg is at or below the 0.00 deg minimum limit for bridge-%s; set Pocket.AngleDeg > 0 deg or enable ShimOrBreakAngle.", s.Neck.Pocket.AngleDeg, s.Bridge.Type),
				Err:       ErrMissingNeckAngle,
			}
		}
	}

	return nil
}

func validateFretDrift(s Spec, fb FretboardLayout) error {
	// 9. Cumulative fret-slot tolerance drift <= 0.13 mm from nut datum.
	round3 := func(v float64) float64 { return math.Round(v*1000) / 1000 }
	bassMeasured := make([]float64, len(fb.Slots))
	trebleMeasured := make([]float64, len(fb.Slots))
	for i, slot := range fb.Slots {
		bassMeasured[i] = round3(slot.BassDistFromNutMM)
		trebleMeasured[i] = round3(slot.TrebleDistFromNutMM)
	}
	if err := ValidateFretPositions(fb.ScaleBassMM, bassMeasured); err != nil {
		return err
	}
	if s.Neck.Scale.IsMultiscale() {
		if err := ValidateFretPositions(fb.ScaleTrebleMM, trebleMeasured); err != nil {
			return err
		}
	}
	return nil
}

func hasPickguardBridgeP90(pickups []PickupSpec) bool {
	found := false
	for _, pu := range pickups {
		if pu.Slot == "bridge" && (pu.MountType == "" || pu.MountType == mountPickguard) &&
			strings.HasPrefix(strings.ToLower(pu.Type), "p90") {
			found = true
			break
		}
	}
	return found
}
