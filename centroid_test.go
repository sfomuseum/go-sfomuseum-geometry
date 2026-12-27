package geometry

import (
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
)

func TestCentroid(t *testing.T) {
	triangle := geojson.NewFeature(orb.Polygon{{{0, 0}, {6, 0}, {0, 12}, {0, 0}}})
	lon, lat, err := CentroidWithFeature(t.Context(), triangle)
	if err != nil {
		t.Fatal(err)
	}
	if lon != 2 || lat != 4 {
		t.Errorf("got (%v, %v), want (2, 4)", lon, lat)
	}
}
