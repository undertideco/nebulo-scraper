package main

import (
	"context"
	"fmt"

	scraper "github.com/undertideco/nebulo-scraper"
)

type stubbedGeocoder struct{}

func (stubbedGeocoder) LatLng(context.Context, string) (scraper.Location, error) {
	return scraper.Location{}, nil
}

func (stubbedGeocoder) Address(_ context.Context, lat, lng float64) (string, error) {
	return fmt.Sprintf("stubbed address (%.6f, %.6f)", lat, lng), nil
}
