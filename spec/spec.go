// Package spec holds the data both the Go and the TypeScript outline checks
// read: the hardware keep-out zones and the test vectors every implementation
// must agree on.
package spec

import _ "embed"

// KeepoutZones is keepout-zones.json: per body, the pickups, bridge, knobs,
// switch and neck pocket the body outline must contain, in centimetres.
//
//go:embed keepout-zones.json
var KeepoutZones []byte
