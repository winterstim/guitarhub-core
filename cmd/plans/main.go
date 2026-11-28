package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	plans "github.com/winterstim/guitarhub-core/plans"
	"github.com/winterstim/guitarhub-core/plans/render"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		var ve *plans.ValidationError
		if errors.As(err, &ve) {
			fmt.Fprintf(os.Stderr, "error [%s]: %v\n", ve.Code, ve)
		} else {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("plans", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		inPath      string
		outDir      string
		formatsCSV  string
		inputFormat string
		dxfVersion  string
		layerStyle  string
		datum       string
		offsetMM    float64
	)
	fs.StringVar(&inPath, "in", "", "path to input spec.json or GuitarHub document.json (required)")
	fs.StringVar(&outDir, "out", "", "output directory (required)")
	fs.StringVar(&formatsCSV, "formats", "svg,dxf,pdf,md", "comma-separated output formats: svg,dxf,pdf,md")
	fs.StringVar(&inputFormat, "input-format", "auto", "input JSON format: auto, spec, or document")
	fs.StringVar(&dxfVersion, "dxf-version", "r12", "DXF version: r12 (native POLYLINE) or 2000 (LWPOLYLINE)")
	fs.StringVar(&layerStyle, "layer-style", string(render.LayerStyleGeneric), "DXF layer style: generic, vcarve, or fusion")
	fs.StringVar(&datum, "datum", plans.DatumCenterlineBridge, "CNC zero datum: centerline-bridge, centerline-nut, or neck-pocket")
	fs.Float64Var(&offsetMM, "offset", 0, "optional routing offset tolerance in mm")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(inPath) == "" {
		return fmt.Errorf("-in is required")
	}
	if strings.TrimSpace(outDir) == "" {
		return fmt.Errorf("-out is required")
	}

	formats, err := parseFormats(formatsCSV)
	if err != nil {
		return err
	}

	dxfOpts := render.DXFOptions{
		Version:    render.DXFVersion(dxfVersion),
		LayerStyle: render.LayerStyle(layerStyle),
	}
	if err := render.ValidateDXFOptions(dxfOpts); err != nil {
		return err
	}

	// The input path is supplied by the CLI user.
	raw, err := os.ReadFile(filepath.Clean(inPath))
	if err != nil {
		return fmt.Errorf("read %s: %w", inPath, err)
	}

	spec, err := decodeInput(raw, inputFormat)
	if err != nil {
		return err
	}

	plan, err := plans.Generate(spec, plans.Options{
		RoutingOffsetMM: offsetMM,
		Datum:           datum,
	})
	if err != nil {
		return err
	}

	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return fmt.Errorf("create output directory %s: %w", outDir, err)
	}

	stem := strings.TrimSuffix(filepath.Base(inPath), filepath.Ext(inPath))
	if stem == "" {
		stem = "guitar-plan"
	}

	return writePlans(formats, outDir, stem, plan, dxfOpts, stdout)
}

func writePlans(formats []string, outDir, stem string, plan plans.Plan, dxfOpts render.DXFOptions, stdout io.Writer) error {
	for _, f := range formats {
		outPath := filepath.Join(outDir, stem+"."+f)
		var buf bytes.Buffer
		var err error
		switch f {
		case "svg":
			err = render.WriteSVG(&buf, plan)
		case "dxf":
			err = render.WriteDXFWithOptions(&buf, plan, dxfOpts)
		case "pdf":
			err = render.WritePDF(&buf, plan)
		case "md":
			err = render.WriteBOM(&buf, plan)
		}
		if err != nil {
			return fmt.Errorf("render %s: %w", f, err)
		}
		if err := os.WriteFile(outPath, buf.Bytes(), 0o600); err != nil {
			return fmt.Errorf("write %s: %w", outPath, err)
		}
		if _, err := fmt.Fprintf(stdout, "wrote %s\n", outPath); err != nil {
			return fmt.Errorf("write status: %w", err)
		}
	}
	return nil
}

func parseFormats(csv string) ([]string, error) {
	parts := strings.Split(csv, ",")
	seen := make(map[string]bool)
	var out []string
	for _, p := range parts {
		f := strings.ToLower(strings.TrimSpace(p))
		if f == "" {
			continue
		}
		switch f {
		case "svg", "dxf", "pdf", "md":
		default:
			return nil, fmt.Errorf("unsupported format %q (allowed: svg, dxf, pdf, md)", f)
		}
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no output formats specified")
	}
	return out, nil
}

func decodeInput(raw []byte, format string) (plans.Spec, error) {
	mode := strings.ToLower(strings.TrimSpace(format))
	if mode == "" || mode == "auto" {
		var probe struct {
			Version *int `json:"version"`
		}
		if err := json.Unmarshal(raw, &probe); err != nil {
			return plans.Spec{}, fmt.Errorf("invalid input JSON: %w", err)
		}
		if probe.Version != nil {
			mode = "document"
		} else {
			mode = "spec"
		}
	}

	switch mode {
	case "document":
		return plans.FromDocumentJSON(raw)
	case "spec":
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		var spec plans.Spec
		if err := dec.Decode(&spec); err != nil {
			return plans.Spec{}, fmt.Errorf("invalid spec JSON: %w", err)
		}
		return spec, nil
	default:
		return plans.Spec{}, fmt.Errorf("unknown -input-format %q (allowed: auto, spec, document)", format)
	}
}
