package aircraft

import (
	"context"
	"encoding/json"
	"FeedDashboard/utils"
	"fmt"
	"net/http"
	"sort"
	"strings"
)

type openSkyResponse struct {
	Time   int64           `json:"time"`
	States [][]interface{} `json:"states"`
}

func fetchAircraftData(ctx context.Context, latMin, lonMin, latMax, lonMax float64, sortBy string) ([]AircraftInfo, error) {
	requestURL := fmt.Sprintf(
		"https://opensky-network.org/api/states/all?lamin=%f&lomin=%f&lamax=%f&lomax=%f",
		latMin, lonMin, latMax, lonMax,
	)

	jsonDecoder := func(index int, resp *http.Response) (openSkyResponse, error) {
		var apiResp openSkyResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			return apiResp, fmt.Errorf("failed decoding OpenSky JSON: %w", err)
		}
		return apiResp, nil
	}

	transformer := func(index int, apiResp openSkyResponse) ([]AircraftInfo, error) {
		if apiResp.States == nil {
			return []AircraftInfo{}, nil
		}

		aircraftList := make([]AircraftInfo, 0, len(apiResp.States))
		for _, state := range apiResp.States {
			if state[5] == nil || state[6] == nil {
				continue
			}
			info := AircraftInfo{
				ICAO24:        getString(state, 0),
				Callsign:      strings.TrimSpace(getString(state, 1)),
				OriginCountry: getString(state, 2),
				OnGround:      getBool(state, 8),
				Altitude:      getFloat(state, 7),
				Velocity:      getFloat(state, 9),
				TrueTrack:     getFloat(state, 10),
				VerticalRate:  getFloat(state, 11),
			}
			aircraftList = append(aircraftList, info)
		}

		switch sortBy {
		case "altitude":
			sort.Slice(aircraftList, func(i, j int) bool { return aircraftList[i].Altitude > aircraftList[j].Altitude })
		case "velocity":
			sort.Slice(aircraftList, func(i, j int) bool { return aircraftList[i].Velocity > aircraftList[j].Velocity })
		}
		return aircraftList, nil
	}

	return utils.NewParallelRequestManager[openSkyResponse, []AircraftInfo]().
		WithURL(requestURL).
		WithDecoder(jsonDecoder).
		WithTransformer(transformer).
		ExecuteSingle(ctx)
}

func getString(slice []interface{}, index int) string {
	if index < 0 || index >= len(slice) || slice[index] == nil {
		return ""
	}
	if s, ok := slice[index].(string); ok {
		return s
	}
	return ""
}

func getFloat(slice []interface{}, index int) float64 {
	if index < 0 || index >= len(slice) || slice[index] == nil {
		return 0
	}
	if f, ok := slice[index].(float64); ok {
		return f
	}
	return 0
}

func getBool(slice []interface{}, index int) bool {
	if index < 0 || index >= len(slice) || slice[index] == nil {
		return false
	}
	if b, ok := slice[index].(bool); ok {
		return b
	}
	return false
}
