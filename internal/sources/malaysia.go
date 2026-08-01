package sources

import (
	"context"

	"github.com/undertideco/nebulo-scraper/internal/httpclient"
)

const malaysiaURL = "https://eqms.doe.gov.my/api3/publicportalapims/mapcaqm"

func scrapeMalaysia(ctx context.Context, r *Runner) ([]City, error) {
	var resp malaysiaResponse
	if err := httpclient.GetJSON(ctx, r.Client, malaysiaURL, &resp); err != nil {
		return nil, err
	}

	cities := make([]City, 0, len(resp.Data))
	for _, station := range resp.Data {
		data := 0
		if station.API != nil {
			data = roundFloat(*station.API)
		}

		cities = append(cities, City{
			Name:   station.StationLocation,
			Region: "Malaysia",
			Data:   data,
			Location: Location{
				Lat: station.Latitude,
				Lng: station.Longitude,
			},
		})
	}

	return cities, nil
}

type malaysiaResponse struct {
	Data []struct {
		API             *float64 `json:"API"`
		StationLocation string   `json:"STATION_LOCATION"`
		Longitude       float64  `json:"LONGITUDE"`
		Latitude        float64  `json:"LATITUDE"`
	} `json:"data"`
}
