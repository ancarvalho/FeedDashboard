package weather

import (
	"time"
)

type WeatherData struct {
	Location      string       `json:"location" db:"location"`
	Units         string       `json:"units" db:"units"`
	HourFormat    string       `json:"hour_format" db:"hour_format"`
	ShowAreaName  bool         `json:"show_area_name" db:"show_area_name"`
	HideLocation  bool         `json:"hide_location" db:"hide_location"`
	Latitude      float64      `json:"latitude" db:"latitude"`
	Longitude     float64      `json:"longitude" db:"longitude"`
	Timezone      string       `json:"timezone" db:"timezone"`
	Place         *PlaceInfo   `json:"place,omitempty" db:"place"`
	Weather       *WeatherInfo `json:"weather,omitempty" db:"weather"`
	FetchError    string       `json:"fetch_error,omitempty" db:"fetch_error"`
	LastFetchedAt int64        `json:"last_fetched_at" db:"last_fetched_at"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type PlaceInfo struct {
	Name      string
	Area      string
	Country   string
	Timezone  string
	location  *time.Location
	Latitude  float64
	Longitude float64
}

type WeatherInfo struct {
	Temperature         int
	ApparentTemperature int
	WeatherCode         int
	CurrentColumn       int
	SunriseColumn       int
	SunsetColumn        int
	Columns             []WeatherColumn
}

type WeatherColumn struct {
	Temperature      int
	Scale            float64
	HasPrecipitation bool
}

func (w *WeatherInfo) WeatherCodeAsString() string {
	if weatherCode, ok := weatherCodeTable[w.WeatherCode]; ok {
		return weatherCode
	}
	return "Unknown"
}

var weatherCodeTable = map[int]string{
	0:  "Clear Sky",
	1:  "Mainly Clear",
	2:  "Partly Cloudy",
	3:  "Overcast",
	45: "Fog",
	48: "Rime Fog",
	51: "Drizzle",
	53: "Drizzle",
	55: "Drizzle",
	56: "Drizzle",
	57: "Drizzle",
	61: "Rain",
	63: "Moderate Rain",
	65: "Heavy Rain",
	66: "Freezing Rain",
	67: "Freezing Rain",
	71: "Snow",
	73: "Moderate Snow",
	75: "Heavy Snow",
	77: "Snow Grains",
	80: "Rain",
	81: "Moderate Rain",
	82: "Heavy Rain",
	85: "Snow",
	86: "Snow",
	95: "Thunderstorm",
	96: "Thunderstorm",
	99: "Thunderstorm",
}
