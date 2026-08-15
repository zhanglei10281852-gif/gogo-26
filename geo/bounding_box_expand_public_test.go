package geo

import (
	"math"
	"testing"
)

func expansionMeters(longitudeDegrees float64) float64 {
	return longitudeDegrees * math.Pi / 180 * earthRadiusMeters
}

func TestBoundingBoxExpandSaturatesFullLongitude(t *testing.T) {
	tests := []struct {
		name   string
		box    BoundingBox
		meters float64
	}{
		{
			name:   "global box with small expansion",
			box:    BoundingBox{South: -80, West: -180, North: 80, East: 180},
			meters: expansionMeters(1),
		},
		{
			name:   "ordinary box expands beyond 360 degrees",
			box:    BoundingBox{South: -1, West: -170, North: 1, East: 170},
			meters: expansionMeters(11),
		},
		{
			name:   "dateline crossing box expands beyond 360 degrees",
			box:    BoundingBox{South: -1, West: 170, North: 1, East: -170},
			meters: expansionMeters(171),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expanded, err := tt.box.Expand(tt.meters)
			if err != nil {
				t.Fatal(err)
			}
			if expanded.West != -180 || expanded.East != 180 {
				t.Fatalf("longitude interval = [%g,%g], want [-180,180]", expanded.West, expanded.East)
			}
			if !expanded.Contains(Point{Lat: 0, Lon: 0}, BoundaryIncluded) {
				t.Fatalf("expanded box excludes interior point: %+v", expanded)
			}
		})
	}
}
