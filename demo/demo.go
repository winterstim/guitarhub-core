// Package demo holds the sample catalogue the demo server serves. Every
// shape and price in it is made up for trying the API.
package demo

import _ "embed"

//go:embed catalogue.json
var Catalogue []byte
