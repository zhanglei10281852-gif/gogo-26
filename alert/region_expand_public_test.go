package alert

import (
	"math"
	"testing"
	"time"

	"firescope/geo"
	"firescope/incident"
)

func TestGlobalExpandedRegionRoutesIncident(t *testing.T) {
	const earthRadiusMeters = 6371008.8
	box := geo.BoundingBox{South: -10, West: -150, North: 10, East: 170}
	expanded, err := box.Expand(25 * math.Pi / 180 * earthRadiusMeters)
	if err != nil {
		t.Fatal(err)
	}
	region, err := geo.NewPolygon([]geo.Point{
		{Lat: expanded.South, Lon: expanded.West},
		{Lat: expanded.South, Lon: expanded.East},
		{Lat: expanded.North, Lon: expanded.East},
		{Lat: expanded.North, Lon: expanded.West},
	})
	if err != nil {
		t.Fatal(err)
	}

	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	config := incident.DefaultConfig()
	config.ActivationEvidence = 1
	config.ActivationSources = 1
	tracker, err := incident.NewTracker(config)
	if err != nil {
		t.Fatal(err)
	}
	item, err := tracker.Ingest(incident.Candidate{
		EvidenceID: "global-region-evidence",
		Source:     "satellite",
		ObservedAt: at,
		Location:   geo.Point{Lat: 0, Lon: 0},
		FRP:        20,
		Confidence: 80,
	})
	if err != nil {
		t.Fatal(err)
	}

	router, err := NewRouter([]Rule{{
		ID:             "global-region",
		Region:         &region,
		MinFRP:         10,
		MinConfidence:  50,
		Statuses:       []incident.Status{incident.ActiveStatus},
		Channels:       []string{"operations"},
		Severity:       Warning,
		SuppressionFor: time.Hour,
	}})
	if err != nil {
		t.Fatal(err)
	}
	alerts, err := router.Route(item, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(alerts) != 1 {
		t.Fatalf("global expanded region routed %d alerts, want 1; expanded box: %+v", len(alerts), expanded)
	}
}
