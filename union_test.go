package geometry

import (
	"testing"

	"github.com/paulmach/orb/geojson"
)

func TestUnionFeatures(t *testing.T) {
	left := rectangle(0, 0, 2, 2)
	right := rectangle(1, 0, 3, 2)
	got, err := UnionFeatures(t.Context(), left, right)
	if err != nil {
		t.Fatal(err)
	}
	assertGeometry(t, got, "POLYGON ((0 0, 3 0, 3 2, 0 2, 0 0))")
}

func TestUnionFeatureCollection(t *testing.T) {
	left := geojson.NewFeatureCollection().Append(rectangle(0, 0, 2, 2))
	right := geojson.NewFeatureCollection().Append(rectangle(2, 0, 4, 2))
	got, err := UnionFeatureCollection(t.Context(), left, geojson.NewFeatureCollection(), right)
	if err != nil {
		t.Fatal(err)
	}
	assertGeometry(t, singleFeature(t, got), "POLYGON ((0 0, 4 0, 4 2, 0 2, 0 0))")
}

func TestUnionFeaturesEmpty(t *testing.T) {
	if _, err := UnionFeatures(t.Context()); err == nil {
		t.Error("expected an error for no features")
	}
}

func TestUnionFeatureCollectionEmpty(t *testing.T) {
	if _, err := UnionFeatureCollection(t.Context(), geojson.NewFeatureCollection()); err == nil {
		t.Error("expected an error for an empty feature collection")
	}
}
