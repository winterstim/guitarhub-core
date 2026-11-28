package demo

import (
	"encoding/json"
	"testing"

	"github.com/winterstim/guitarhub-core/outline"
)

// The demo shapes must be buildable, or the first thing a visitor tries fails.
func TestDemoOutlinesAreBuildable(t *testing.T) {
	var c struct {
		Bodies []struct {
			ID      string          `json:"id"`
			Outline []outline.Point `json:"outline"`
		} `json:"bodies"`
	}
	if err := json.Unmarshal(Catalogue, &c); err != nil {
		t.Fatal(err)
	}
	for _, b := range c.Bodies {
		if err := outline.Check(b.Outline, b.ID); err != nil {
			t.Errorf("%s: %v", b.ID, err)
		}
	}
}
