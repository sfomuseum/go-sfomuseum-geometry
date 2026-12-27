package geometry

import (
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
	"github.com/twpayne/go-geos"
)

func rectangle(x1, y1, x2, y2 float64) *geojson.Feature {
	b := orb.Bound{Min: orb.Point{x1, y1}, Max: orb.Point{x2, y2}}
	return geojson.NewFeature(b.ToPolygon())
}

func singleFeature(t *testing.T, fc *geojson.FeatureCollection) *geojson.Feature {
	t.Helper()
	if len(fc.Features) != 1 {
		t.Fatalf("got %d features, want 1", len(fc.Features))
	}
	return fc.Features[0]
}

// GEOS can reverse rings or retain intermediate vertices after an overlay.
func assertGeometry(t *testing.T, got *geojson.Feature, wantWKT string) {
	t.Helper()
	g, err := OrbGeometryToGeosGeometry(t.Context(), got.Geometry)
	if err != nil {
		t.Fatal(err)
	}
	want, err := geos.NewGeomFromWKT(wantWKT)
	if err != nil {
		t.Fatal(err)
	}
	if !g.Equals(want) {
		t.Errorf("got %s, want %s", g.ToWKT(), wantWKT)
	}
}

func TestOrbGeometryToGeosGeometry(t *testing.T) {
	polygon := orb.Polygon{
		{{0, 0}, {5, 0}, {5, 4}, {0, 4}, {0, 0}},
		{{1, 1}, {1, 3}, {3, 3}, {3, 1}, {1, 1}},
	}
	got, err := OrbGeometryToGeosGeometry(t.Context(), polygon)
	if err != nil {
		t.Fatal(err)
	}
	if area := got.Area(); area != 16 {
		t.Errorf("area with hole = %v, want 16", area)
	}
}

func TestGeosGeometryToOrbGeometry(t *testing.T) {
	line, err := geos.NewGeomFromWKT("LINESTRING (-2 3, 1 4, 8 5)")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GeosGeometryToOrbGeometry(t.Context(), line)
	if err != nil {
		t.Fatal(err)
	}
	want := orb.LineString{{-2, 3}, {1, 4}, {8, 5}}
	if ls, ok := got.(orb.LineString); !ok || !ls.Equal(want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}
