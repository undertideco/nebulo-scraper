package sources

import (
	"encoding/json"
	"testing"
)

func TestMacauResponseIgnoresTopLevelMetadata(t *testing.T) {
	payload := []byte(`{
		"datetime": "2026-07-05 14:45",
		"enhopolu": {
			"DDTT": "2026070514",
			"HE_PM2_5": "9.000"
		}
	}`)

	var resp map[string]json.RawMessage
	if err := json.Unmarshal(payload, &resp); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	station, err := decodeMacauStation(resp["enhopolu"])
	if err != nil {
		t.Fatalf("decodeMacauStation() error = %v", err)
	}
	if got := roundOptionalFloatStringDefault(station.HEPM25, 0); got != 9 {
		t.Fatalf("enhopolu HE_PM2_5 = %d, want 9", got)
	}
}

func TestMalaysiaResponseAcceptsDirectStationFieldsAndNullAPI(t *testing.T) {
	payload := []byte(`{
		"data": [
			{"ID": 1, "API": 46.0, "STATION_LOCATION": "A", "LONGITUDE": 100.1, "LATITUDE": 3.1},
			{"ID": 2, "API": null, "STATION_LOCATION": "B", "LONGITUDE": 100.2, "LATITUDE": 3.2}
		]
	}`)

	var resp malaysiaResponse
	if err := json.Unmarshal(payload, &resp); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if len(resp.Data) != 2 {
		t.Fatalf("len(resp.Data) = %d, want 2", len(resp.Data))
	}
	if resp.Data[0].API == nil || roundFloat(*resp.Data[0].API) != 46 {
		t.Fatalf("first API = %#v, want 46.0", resp.Data[0].API)
	}
	if resp.Data[0].StationLocation != "A" || resp.Data[0].Latitude != 3.1 || resp.Data[0].Longitude != 100.1 {
		t.Fatalf("first station = %#v, want direct station fields", resp.Data[0])
	}
	if resp.Data[1].API != nil {
		t.Fatalf("second API = %#v, want nil", *resp.Data[1].API)
	}
}
