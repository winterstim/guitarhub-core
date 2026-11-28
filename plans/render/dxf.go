package render

import (
	"bytes"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	plans "github.com/winterstim/guitarhub-core/plans"
)

// DXFVersion selects the DXF target format emitted by WriteDXFVersion.
type DXFVersion string

const (
	// DXFVersionR12 emits AutoCAD R12 ASCII DXF (AC1009) using native POLYLINE/VERTEX/SEQEND.
	DXFVersionR12 DXFVersion = "r12"
	// DXFVersion2000 emits AutoCAD 2000 ASCII DXF (AC1015) using LWPOLYLINE.
	DXFVersion2000 DXFVersion = "2000"
)

// DXFOptions configures DXF version and layer-naming style for WriteDXFWithOptions.
type DXFOptions struct {
	Version    DXFVersion
	LayerStyle LayerStyle
}

// ValidateDXFOptions validates opts without writing output.
func ValidateDXFOptions(opts DXFOptions) error {
	if _, _, err := normalizeDXFVersion(opts.Version); err != nil {
		return err
	}
	if _, err := normalizeLayerStyle(opts.LayerStyle); err != nil {
		return err
	}
	return nil
}

type dxfLayerSpec struct {
	name     string
	color    int
	linetype string
}

// WriteDXF renders p in deterministic DXF R12 ASCII format with millimetre units.
func WriteDXF(w io.Writer, p plans.Plan) error {
	return WriteDXFWithOptions(w, p, DXFOptions{
		Version:    DXFVersionR12,
		LayerStyle: LayerStyleGeneric,
	})
}

// WriteDXFVersion renders p in deterministic ASCII DXF format for the requested
// DXFVersion (DXFVersionR12 or DXFVersion2000). Empty ver defaults to DXFVersionR12.
func WriteDXFVersion(w io.Writer, p plans.Plan, ver DXFVersion) error {
	return WriteDXFWithOptions(w, p, DXFOptions{
		Version:    ver,
		LayerStyle: LayerStyleGeneric,
	})
}

// WriteDXFWithOptions renders p in deterministic ASCII DXF format with coordinates
// shifted so p.DatumOrigin sits at (0, 0), using the requested DXFVersion and LayerStyle.
func WriteDXFWithOptions(w io.Writer, p plans.Plan, opts DXFOptions) error {
	normVer, acadVer, err := normalizeDXFVersion(opts.Version)
	if err != nil {
		return err
	}
	normStyle, err := normalizeLayerStyle(opts.LayerStyle)
	if err != nil {
		return err
	}

	var buf bytes.Buffer

	writeDXFHeader(&buf, p.Bounds, p.DatumOrigin, acadVer)
	writeDXFTables(&buf, collectDXFLayers(p.Layers, normStyle))
	writeDXFEntities(&buf, p.Layers, p.DatumOrigin, normVer, normStyle)

	writeDXFPair(&buf, 0, "EOF")

	_, err = w.Write(buf.Bytes())
	return err
}

func normalizeDXFVersion(ver DXFVersion) (DXFVersion, string, error) {
	switch DXFVersion(strings.ToLower(strings.TrimSpace(string(ver)))) {
	case "", DXFVersionR12:
		return DXFVersionR12, "AC1009", nil
	case DXFVersion2000:
		return DXFVersion2000, "AC1015", nil
	default:
		return "", "", fmt.Errorf("unsupported DXF version %q: want %q or %q", ver, DXFVersionR12, DXFVersion2000)
	}
}

func writeDXFHeader(buf *bytes.Buffer, b plans.Bounds, origin plans.Point, acadVer string) {
	minX, minY, maxX, maxY := 0.0, 0.0, 0.0, 0.0
	if b.Valid() {
		minX, minY = b.MinX-origin.X, b.MinY-origin.Y
		maxX, maxY = b.MaxX-origin.X, b.MaxY-origin.Y
	}

	writeDXFPair(buf, 0, "SECTION")
	writeDXFPair(buf, 2, "HEADER")

	writeDXFPair(buf, 9, "$ACADVER")
	writeDXFPair(buf, 1, acadVer)

	writeDXFPair(buf, 9, "$INSUNITS")
	writeDXFPair(buf, 70, "4")

	writeDXFPair(buf, 9, "$MEASUREMENT")
	writeDXFPair(buf, 70, "1")

	writeDXFPair(buf, 9, "$EXTMIN")
	writeDXFPair(buf, 10, FmtMM(minX))
	writeDXFPair(buf, 20, FmtMM(minY))
	writeDXFPair(buf, 30, "0")

	writeDXFPair(buf, 9, "$EXTMAX")
	writeDXFPair(buf, 10, FmtMM(maxX))
	writeDXFPair(buf, 20, FmtMM(maxY))
	writeDXFPair(buf, 30, "0")

	writeDXFPair(buf, 0, "ENDSEC")
}

func writeDXFTables(buf *bytes.Buffer, layers []dxfLayerSpec) {
	writeDXFPair(buf, 0, "SECTION")
	writeDXFPair(buf, 2, "TABLES")

	// LTYPE table
	writeDXFPair(buf, 0, "TABLE")
	writeDXFPair(buf, 2, "LTYPE")
	writeDXFPair(buf, 70, "2")

	writeDXFLType(buf, dxfContinuous, "Solid line", nil)
	writeDXFLType(buf, "CENTER", "Center ____ _ ____ _ ____", []float64{8, -2, 2, -2})

	writeDXFPair(buf, 0, "ENDTAB")

	// LAYER table
	writeDXFPair(buf, 0, "TABLE")
	writeDXFPair(buf, 2, "LAYER")
	writeDXFPair(buf, 70, strconv.Itoa(len(layers)))

	for _, l := range layers {
		writeDXFPair(buf, 0, "LAYER")
		writeDXFPair(buf, 2, l.name)
		writeDXFPair(buf, 70, "0")
		writeDXFPair(buf, 62, strconv.Itoa(l.color))
		writeDXFPair(buf, 6, l.linetype)
	}

	writeDXFPair(buf, 0, "ENDTAB")
	writeDXFPair(buf, 0, "ENDSEC")
}

func writeDXFLType(buf *bytes.Buffer, name, desc string, pattern []float64) {
	totalLen := 0.0
	for _, seg := range pattern {
		if seg < 0 {
			totalLen += -seg
		} else {
			totalLen += seg
		}
	}

	writeDXFPair(buf, 0, "LTYPE")
	writeDXFPair(buf, 2, name)
	writeDXFPair(buf, 70, "0")
	writeDXFPair(buf, 3, desc)
	writeDXFPair(buf, 72, "65")
	writeDXFPair(buf, 73, strconv.Itoa(len(pattern)))
	writeDXFPair(buf, 40, FmtMM(totalLen))
	for _, seg := range pattern {
		writeDXFPair(buf, 49, FmtMM(seg))
	}
}

func writeDXFEntities(buf *bytes.Buffer, layers []plans.Layer, origin plans.Point, ver DXFVersion, style LayerStyle) {
	writeDXFPair(buf, 0, "SECTION")
	writeDXFPair(buf, 2, "ENTITIES")

	for _, layer := range layers {
		for _, r := range layer.Routes {
			if len(r.Points) == 0 {
				continue
			}
			dxfLayer := routeDXFLayer(layer, r, style)
			if ver == DXFVersion2000 {
				writeDXFLWPolyline(buf, dxfLayer, r, origin)
			} else {
				writeDXFPolyline(buf, dxfLayer, r, origin)
			}
		}
		for _, ln := range layer.Lines {
			writeDXFLine(buf, lineDXFLayer(layer, ln, style), ln, origin)
		}
		for _, h := range layer.Holes {
			writeDXFCircle(buf, holeDXFLayer(layer, h, style), h, origin)
		}
		for _, txt := range layer.Texts {
			writeDXFText(buf, textDXFLayer(layer, style), txt, origin)
		}
	}

	writeDXFPair(buf, 0, "ENDSEC")
}

func routeDXFLayer(layer plans.Layer, r plans.Route, style LayerStyle) string {
	return DXFLayerNameWithStyle(layer.Name, effectiveFace(r.Face, layer.Face), r.DepthMM, r.Through, style)
}

func lineDXFLayer(layer plans.Layer, ln plans.Line, style LayerStyle) string {
	return DXFLayerNameWithStyle(layer.Name, effectiveFace(ln.Face, layer.Face), ln.DepthMM, false, style)
}

func holeDXFLayer(layer plans.Layer, h plans.Hole, style LayerStyle) string {
	return DXFLayerNameWithStyle(layer.Name, effectiveFace(h.Face, layer.Face), h.DepthMM, h.Through, style)
}

func textDXFLayer(layer plans.Layer, style LayerStyle) string {
	return DXFLayerNameWithStyle(layer.Name, layer.Face, layer.DepthMM, false, style)
}

func writeDXFPolyline(buf *bytes.Buffer, layerName string, r plans.Route, origin plans.Point) {
	closedFlag := "0"
	if r.Closed {
		closedFlag = "1"
	}
	writeDXFPair(buf, 0, "POLYLINE")
	writeDXFPair(buf, 8, layerName)
	writeDXFPair(buf, 66, "1")
	writeDXFPair(buf, 70, closedFlag)
	writeDXFPair(buf, 10, "0")
	writeDXFPair(buf, 20, "0")
	writeDXFPair(buf, 30, "0")
	for _, pt := range r.Points {
		writeDXFPair(buf, 0, "VERTEX")
		writeDXFPair(buf, 8, layerName)
		writeDXFPair(buf, 10, FmtMM(pt.X-origin.X))
		writeDXFPair(buf, 20, FmtMM(pt.Y-origin.Y))
		writeDXFPair(buf, 30, "0")
	}
	writeDXFPair(buf, 0, "SEQEND")
	writeDXFPair(buf, 8, layerName)
}

func writeDXFLWPolyline(buf *bytes.Buffer, layerName string, r plans.Route, origin plans.Point) {
	closedFlag := "0"
	if r.Closed {
		closedFlag = "1"
	}
	writeDXFPair(buf, 0, "LWPOLYLINE")
	writeDXFPair(buf, 8, layerName)
	writeDXFPair(buf, 90, strconv.Itoa(len(r.Points)))
	writeDXFPair(buf, 70, closedFlag)
	for _, pt := range r.Points {
		writeDXFPair(buf, 10, FmtMM(pt.X-origin.X))
		writeDXFPair(buf, 20, FmtMM(pt.Y-origin.Y))
	}
}

func writeDXFLine(buf *bytes.Buffer, layerName string, ln plans.Line, origin plans.Point) {
	writeDXFPair(buf, 0, "LINE")
	writeDXFPair(buf, 8, layerName)
	writeDXFPair(buf, 10, FmtMM(ln.Start.X-origin.X))
	writeDXFPair(buf, 20, FmtMM(ln.Start.Y-origin.Y))
	writeDXFPair(buf, 30, "0")
	writeDXFPair(buf, 11, FmtMM(ln.End.X-origin.X))
	writeDXFPair(buf, 21, FmtMM(ln.End.Y-origin.Y))
	writeDXFPair(buf, 31, "0")
}

func writeDXFCircle(buf *bytes.Buffer, layerName string, h plans.Hole, origin plans.Point) {
	writeDXFPair(buf, 0, "CIRCLE")
	writeDXFPair(buf, 8, layerName)
	writeDXFPair(buf, 10, FmtMM(h.Center.X-origin.X))
	writeDXFPair(buf, 20, FmtMM(h.Center.Y-origin.Y))
	writeDXFPair(buf, 30, "0")
	writeDXFPair(buf, 40, FmtMM(h.DiameterMM/2))
}

func writeDXFText(buf *bytes.Buffer, layerName string, t plans.TextItem, origin plans.Point) {
	cleanText := strings.NewReplacer("\r", "", "\n", "").Replace(t.Text)
	writeDXFPair(buf, 0, "TEXT")
	writeDXFPair(buf, 8, layerName)
	writeDXFPair(buf, 10, FmtMM(t.Pos.X-origin.X))
	writeDXFPair(buf, 20, FmtMM(t.Pos.Y-origin.Y))
	writeDXFPair(buf, 30, "0")
	writeDXFPair(buf, 40, FmtMM(t.HeightMM))
	writeDXFPair(buf, 1, cleanText)
}

func collectDXFLayers(layers []plans.Layer, style LayerStyle) []dxfLayerSpec {
	byName := make(map[string]dxfLayerSpec)
	add := func(baseLayer, dxfName string) {
		if _, exists := byName[dxfName]; exists {
			return
		}
		color, linetype := dxfLayerStyle(baseLayer)
		byName[dxfName] = dxfLayerSpec{
			name:     dxfName,
			color:    color,
			linetype: linetype,
		}
	}

	for _, layer := range layers {
		for _, r := range layer.Routes {
			if len(r.Points) == 0 {
				continue
			}
			add(layer.Name, routeDXFLayer(layer, r, style))
		}
		for _, ln := range layer.Lines {
			add(layer.Name, lineDXFLayer(layer, ln, style))
		}
		for _, h := range layer.Holes {
			add(layer.Name, holeDXFLayer(layer, h, style))
		}
		for range layer.Texts {
			add(layer.Name, textDXFLayer(layer, style))
		}
	}

	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]dxfLayerSpec, len(names))
	for i, name := range names {
		out[i] = byName[name]
	}
	return out
}

var dxfStyles = map[string]struct {
	color    int
	linetype string
}{
	plans.LayerOutline:          {7, dxfContinuous},
	plans.LayerNeckPocket:       {5, dxfContinuous},
	plans.LayerPickupRoutes:     {1, dxfContinuous},
	plans.LayerControlCavity:    {6, dxfContinuous},
	plans.LayerControlPlate:     {5, dxfContinuous},
	plans.LayerSwitchCavity:     {6, dxfContinuous},
	plans.LayerBridge:           {3, dxfContinuous},
	plans.LayerTremBlockRoute:   {3, dxfContinuous},
	plans.LayerTremSpringCavity: {4, dxfContinuous},
	plans.LayerBackPlate:        {6, dxfContinuous},
	plans.LayerStringFerrules:   {2, dxfContinuous},
	plans.LayerHoles:            {2, dxfContinuous},
	plans.LayerFretSlots:        {4, dxfContinuous},
	plans.LayerDatum:            {4, dxfContinuous},
	plans.LayerCenterline:       {7, "CENTER"},
	plans.LayerText:             {7, dxfContinuous},
}

func dxfLayerStyle(layerName string) (int, string) {
	style, ok := dxfStyles[strings.ToUpper(strings.TrimSpace(layerName))]
	if !ok {
		return 7, dxfContinuous
	}
	return style.color, style.linetype
}

func writeDXFPair(buf *bytes.Buffer, code int, value string) {
	fmt.Fprintf(buf, "%d\n%s\n", code, value)
}
