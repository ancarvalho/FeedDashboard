package weather

import (
	"context"
	"FeedDashboard/utils"

	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

var (
	timeLabels12h = [12]string{"2am", "4am", "6am", "8am", "10am", "12pm", "2pm", "4pm", "6pm", "8pm", "10pm", "12am"}
	timeLabels24h = [12]string{"02:00", "04:00", "06:00", "08:00", "10:00", "12:00", "14:00", "16:00", "18:00", "20:00", "22:00", "00:00"}
)

type openMeteoPlacesResponseJson struct {
	Results []struct {
		Name      string  `json:"name"`
		Area      string  `json:"admin1"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Timezone  string  `json:"timezone"`
		Country   string  `json:"country"`
	} `json:"results"`
}

type openMeteoWeatherResponseJson struct {
	Daily struct {
		Sunrise []int64 `json:"sunrise"`
		Sunset  []int64 `json:"sunset"`
	} `json:"daily"`
	Hourly struct {
		Temperature              []float64 `json:"temperature_2m"`
		PrecipitationProbability []int     `json:"precipitation_probability"`
	} `json:"hourly"`
	Current struct {
		Temperature         float64 `json:"temperature_2m"`
		ApparentTemperature float64 `json:"apparent_temperature"`
		WeatherCode         int     `json:"weather_code"`
	} `json:"current"`
}

func parsePlaceName(name string) (string, string) {
	parts := strings.Split(name, ",")
	if len(parts) == 1 {
		return name, ""
	}
	if len(parts) == 2 {
		return parts[0] + ", " + strings.TrimSpace(parts[1]), ""
	}
	return parts[0] + ", " + strings.TrimSpace(parts[2]), strings.TrimSpace(parts[1])
}

func fetchOpenMeteoPlaceFromName(ctx context.Context, location string) (*PlaceInfo, error) {
	location, area := parsePlaceName(location)
	requestURL := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=20&language=en&format=json", url.QueryEscape(location))

	jsonDecoder := func(index int, resp *http.Response) (openMeteoPlacesResponseJson, error) {
		var responseJson openMeteoPlacesResponseJson
		err := json.NewDecoder(resp.Body).Decode(&responseJson)
		return responseJson, err
	}

	return utils.NewParallelRequestManager[openMeteoPlacesResponseJson, *PlaceInfo]().
		WithURL(requestURL).
		WithDecoder(jsonDecoder).
		WithTransformer(placeInfoTransform(location, area)).
		ExecuteSingle(ctx)
}

func placeInfoTransform(location, area string) func(index int, decoded openMeteoPlacesResponseJson) (*PlaceInfo, error) {
	return func(index int, decoded openMeteoPlacesResponseJson) (*PlaceInfo, error) {
		if len(decoded.Results) == 0 {
			return nil, fmt.Errorf("no places found for %s", location)
		}

		var result *struct {
			Name      string  `json:"name"`
			Area      string  `json:"admin1"`
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
			Timezone  string  `json:"timezone"`
			Country   string  `json:"country"`
		}

		if area != "" {
			areaLower := strings.ToLower(area)
			for i := range decoded.Results {
				if strings.ToLower(decoded.Results[i].Area) == areaLower {
					result = &decoded.Results[i]
					break
				}
			}
			if result == nil {
				return nil, fmt.Errorf("no place found for %s in %s", location, area)
			}
		} else {
			result = &decoded.Results[0]
		}

		loc, err := time.LoadLocation(result.Timezone)
		if err != nil {
			return nil, fmt.Errorf("loading location timezone: %w", err)
		}

		return &PlaceInfo{
			Name: result.Name, Area: result.Area, Country: result.Country, Timezone: result.Timezone,
			Latitude: result.Latitude, Longitude: result.Longitude, location: loc,
		}, nil
	}
}

func fetchWeatherForOpenMeteoPlace(ctx context.Context, place *PlaceInfo, units string) (*WeatherInfo, error) {
	query := url.Values{}
	temperatureUnit := "celsius"
	if units == "imperial" {
		temperatureUnit = "fahrenheit"
	}

	query.Add("latitude", fmt.Sprintf("%f", place.Latitude))
	query.Add("longitude", fmt.Sprintf("%f", place.Longitude))
	query.Add("timeformat", "unixtime")
	query.Add("timezone", place.Timezone)
	query.Add("forecast_days", "1")
	query.Add("current", "temperature_2m,apparent_temperature,weather_code")
	query.Add("hourly", "temperature_2m,precipitation_probability")
	query.Add("daily", "sunrise,sunset")
	query.Add("temperature_unit", temperatureUnit)
	requestURL := "https://api.open-meteo.com/v1/forecast?" + query.Encode()

	jsonDecoder := func(index int, resp *http.Response) (openMeteoWeatherResponseJson, error) {
		var responseJson openMeteoWeatherResponseJson
		err := json.NewDecoder(resp.Body).Decode(&responseJson)
		return responseJson, err
	}

	return utils.NewParallelRequestManager[openMeteoWeatherResponseJson, *WeatherInfo]().
		WithURL(requestURL).
		WithDecoder(jsonDecoder).
		WithTransformer(weatherInfoTransform(place.location)).
		ExecuteSingle(ctx)
}

func weatherInfoTransform(location *time.Location) func(index int, decoded openMeteoWeatherResponseJson) (*WeatherInfo, error) {
	return func(index int, decoded openMeteoWeatherResponseJson) (*WeatherInfo, error) {
		if len(decoded.Hourly.Temperature) < 24 {
			return nil, errors.New("incomplete hourly data from API")
		}

		now := time.Now().In(location)
		bars := make([]WeatherColumn, 0, 12)
		currentBar := now.Hour() / 2
		sunriseBar := time.Unix(decoded.Daily.Sunrise[0], 0).In(location).Hour() / 2
		sunsetBar := (time.Unix(decoded.Daily.Sunset[0], 0).In(location).Hour() - 1) / 2
		if sunsetBar < 0 {
			sunsetBar = 0
		}

		temperatures := make([]int, 12)
		precipitations := make([]bool, 12)
		t := decoded.Hourly.Temperature
		p := decoded.Hourly.PrecipitationProbability

		for i := 0; i < 24; i += 2 {
			idx := i / 2
			if idx == currentBar {
				temperatures[idx] = int(math.Round(decoded.Current.Temperature))
			} else {
				temperatures[idx] = int(math.Round((t[i] + t[i+1]) / 2))
			}
			precipitations[idx] = (p[i]+p[i+1])/2 > 75
		}

		minT, maxT := slices.Min(temperatures), slices.Max(temperatures)
		tempRange := float64(maxT - minT)

		for i := 0; i < 12; i++ {
			var scale float64 = 1.0
			if tempRange > 0 {
				scale = float64(temperatures[i]-minT) / tempRange
			}
			bars = append(bars, WeatherColumn{Temperature: temperatures[i], HasPrecipitation: precipitations[i], Scale: scale})
		}

		return &WeatherInfo{
			Temperature:         int(math.Round(decoded.Current.Temperature)),
			ApparentTemperature: int(math.Round(decoded.Current.ApparentTemperature)),
			WeatherCode:         decoded.Current.WeatherCode,
			CurrentColumn:       currentBar, SunriseColumn: sunriseBar, SunsetColumn: sunsetBar,
			Columns: bars,
		}, nil
	}
}
