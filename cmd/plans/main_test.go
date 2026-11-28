package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI_DocumentInputAllFormats(t *testing.T) {
	outDir := t.TempDir()
	var stdout, stderr bytes.Buffer

	inFile := filepath.Join("..", "..", "plans", "testdata", "guitarhub-sample-doc.json")
	err := run([]string{
		"-in", inFile,
		"-out", outDir,
		"-formats", "svg,dxf,pdf,md",
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("CLI failed: %v\nstderr: %s", err, stderr.String())
	}

	for _, ext := range []string{"svg", "dxf", "pdf", "md"} {
		p := filepath.Join(outDir, "guitarhub-sample-doc."+ext)
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("missing output %s: %v", p, err)
		}
		if len(data) == 0 {
			t.Errorf("empty output %s", p)
		}
		if !strings.Contains(stdout.String(), p) {
			t.Errorf("stdout missing %s", p)
		}
	}

	// Verify -dxf-version=2000 produces AC1015 output.
	out2000 := t.TempDir()
	stdout.Reset()
	stderr.Reset()
	if err := run([]string{
		"-in", inFile,
		"-out", out2000,
		"-formats", "dxf",
		"-dxf-version", "2000",
	}, &stdout, &stderr); err != nil {
		t.Fatalf("CLI dxf-version=2000 failed: %v", err)
	}
	dxfData, err := os.ReadFile(filepath.Join(out2000, "guitarhub-sample-doc.dxf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dxfData), "AC1015") {
		t.Error("expected AC1015 in DXF 2000 output")
	}
}

func TestCLI_LayerStyleAndDatum(t *testing.T) {
	inFile := filepath.Join("..", "..", "plans", "testdata", "guitarhub-sample-doc.json")

	// Single-dash flags: -layer-style=vcarve -datum=centerline-nut
	outVCarve := t.TempDir()
	var stdout, stderr bytes.Buffer
	if err := run([]string{
		"-in", inFile,
		"-out", outVCarve,
		"-formats", "dxf,md",
		"-layer-style", "vcarve",
		"-datum", "centerline-nut",
	}, &stdout, &stderr); err != nil {
		t.Fatalf("CLI -layer-style/-datum failed: %v", err)
	}
	dxfVCarve, err := os.ReadFile(filepath.Join(outVCarve, "guitarhub-sample-doc.dxf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dxfVCarve), "Profile_Outline_Through") || !strings.Contains(string(dxfVCarve), "Ref_Datum") {
		t.Error("expected vcarve layers Profile_Outline_Through and Ref_Datum in DXF output")
	}
	bomNut, err := os.ReadFile(filepath.Join(outVCarve, "guitarhub-sample-doc.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bomNut), "centerline-nut") {
		t.Error("expected centerline-nut in BOM output")
	}

	// Double-dash flags: --layer-style=fusion --datum=neck-pocket
	outFusion := t.TempDir()
	stdout.Reset()
	stderr.Reset()
	if err := run([]string{
		"-in", inFile,
		"-out", outFusion,
		"-formats", "dxf,svg,md",
		"--layer-style", "fusion",
		"--datum", "neck-pocket",
	}, &stdout, &stderr); err != nil {
		t.Fatalf("CLI --layer-style/--datum failed: %v", err)
	}
	dxfFusion, err := os.ReadFile(filepath.Join(outFusion, "guitarhub-sample-doc.dxf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dxfFusion), "Body_Outline") || !strings.Contains(string(dxfFusion), "Annotations") {
		t.Error("expected fusion layers Body_Outline and Annotations in DXF output")
	}
	bomPocket, err := os.ReadFile(filepath.Join(outFusion, "guitarhub-sample-doc.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bomPocket), "neck-pocket") {
		t.Error("expected neck-pocket in BOM output")
	}
}

func TestCLI_Errors(t *testing.T) {
	inFile := filepath.Join("..", "..", "plans", "testdata", "guitarhub-sample-doc.json")
	var stdout, stderr bytes.Buffer
	if err := run([]string{"-out", t.TempDir()}, &stdout, &stderr); err == nil {
		t.Error("expected error when -in is omitted")
	}
	if err := run([]string{"-in", "missing.json", "-out", t.TempDir(), "-formats", "stl"}, &stdout, &stderr); err == nil {
		t.Error("expected error for unsupported format")
	}
	if err := run([]string{"-in", inFile, "-out", t.TempDir(), "-layer-style", "badstyle"}, &stdout, &stderr); err == nil {
		t.Error("expected error for unsupported -layer-style")
	}
	if err := run([]string{"-in", inFile, "-out", t.TempDir(), "-datum", "baddatum"}, &stdout, &stderr); err == nil {
		t.Error("expected error for unsupported -datum")
	}
}
