# go-sfomuseum-geometry

Go package for manipulating geometries, in a SFO Museum context. 

## Documentation

[![Go Reference](https://pkg.go.dev/badge/github.com/sfomuseum/go-sfomuseum-geometry.svg)](https://pkg.go.dev/github.com/sfomuseum/go-sfomuseum-geometry)

## Important

Among the dependencies is the [twpayne/go-geos](twpayne/go-geos) package which, in turn, requires that the `geos` library be present.

With GEOS and its development headers installed, run `go test ./...` to exercise the geometry operations.

## See also

* http://github.com/twpayne/go-geos
* https://github.com/paulmach/orb