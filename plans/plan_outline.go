package plans

func flattenBodyOutline(normalized Spec, opts Options) ([]Point, error) {
	shapeForKeepouts := normalized.Body.Shape
	if opts.SkipDefaultKeepouts {
		shapeForKeepouts = ""
	}

	// Validate control points before spline flattening.
	if err := ValidateOutline(normalized.Body.Outline, shapeForKeepouts, normalized.KeepoutZones); err != nil {
		return nil, err
	}

	var flattened []Point
	if normalized.Body.OutlineMode == "polygon" {
		flattened = make([]Point, len(normalized.Body.Outline))
		copy(flattened, normalized.Body.Outline)
	} else {
		segs := normalized.Body.SplineSegmentsPerPoint
		if opts.SplineSegmentsPerPoint > 0 {
			segs = opts.SplineSegmentsPerPoint
		}
		var err error
		flattened, err = FlattenOutline(normalized.Body.Outline, segs)
		if err != nil {
			return nil, err
		}
		if err := ValidateOutline(flattened, shapeForKeepouts, normalized.KeepoutZones); err != nil {
			return nil, err
		}
	}

	return flattened, nil
}
