package geometry

import (
	"testing"

	"github.com/paulmach/orb/geojson"
)

func TestClip(t *testing.T) {
	source := geojson.NewFeatureCollection().Append(rectangle(0, 0, 2, 4)).Append(rectangle(2, 0, 4, 4))
	clip := geojson.NewFeatureCollection().Append(rectangle(1, 2, 3, 6))
	got, err := ClipFeatureCollection(t.Context(), source, clip)
	if err != nil {
		t.Fatal(err)
	}
	assertGeometry(t, singleFeature(t, got), "POLYGON ((1 2, 3 2, 3 4, 1 4, 1 2))")
}

func TestClipEmptySource(t *testing.T) {
	clip := geojson.NewFeatureCollection().Append(rectangle(0, 0, 1, 1))
	if _, err := ClipFeatureCollection(t.Context(), geojson.NewFeatureCollection(), clip); err == nil {
		t.Error("expected an error for an empty source")
	}
}
