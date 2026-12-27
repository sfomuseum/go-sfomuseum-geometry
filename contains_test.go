package geometry

import (
	"slices"
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
)

func TestContains(t *testing.T) {
	point := geojson.NewFeature(orb.Point{2, 2})
	outer := rectangle(0, 0, 4, 4)
	inner := rectangle(1, 1, 3, 3)
	boundary := rectangle(2, 0, 4, 4)
	outside := rectangle(4, 4, 5, 5)

	got, err := ContainedBy(t.Context(), point, outer, boundary, outside, inner)
	if err != nil {
		t.Fatal(err)
	}
	want := []*geojson.Feature{outer, inner}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
