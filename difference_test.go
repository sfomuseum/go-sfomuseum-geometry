package geometry

import (
	"testing"

	"github.com/paulmach/orb/geojson"
)

func TestDifference(t *testing.T) {
	source := geojson.NewFeatureCollection().Append(rectangle(0, 0, 4, 2))
	clip := geojson.NewFeatureCollection().Append(rectangle(1, -1, 3, 3))
	got, err := DifferenceFeatureCollection(t.Context(), source, clip)
	if err != nil {
		t.Fatal(err)
	}
	assertGeometry(t, singleFeature(t, got), "MULTIPOLYGON (((0 0, 1 0, 1 2, 0 2, 0 0)), ((3 0, 4 0, 4 2, 3 2, 3 0)))")
}

func TestDifferenceEmptyClip(t *testing.T) {
	source := geojson.NewFeatureCollection().Append(rectangle(0, 0, 1, 1))
	if _, err := DifferenceFeatureCollection(t.Context(), source, geojson.NewFeatureCollection()); err == nil {
		t.Error("expected an error for an empty clip")
	}
}

func TestDifferenceGeometriesWithFeatures(t *testing.T) {
	base := rectangle(0, 0, 6, 2)
	base.Properties["name"] = "gallery"
	got, err := DifferenceGeometriesWithFeatures(t.Context(), base, rectangle(0, 0, 2, 2), rectangle(1, 0, 3, 2))
	if err != nil {
		t.Fatal(err)
	}
	assertGeometry(t, got, "POLYGON ((3 0, 6 0, 6 2, 3 2, 3 0))")
	if got.Properties["name"] != "gallery" {
		t.Errorf("lost base properties: %v", got.Properties)
	}
}
