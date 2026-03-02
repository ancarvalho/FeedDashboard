package aircraft


type AircraftData struct {
	CenterLat       float64        `json:"center_lat" db:"center_lat"`
	CenterLon       float64        `json:"center_lon" db:"center_lon"`
	RadiusKM        int            `json:"radius_km" db:"radius_km"`
	CollapseAfter   int            `json:"collapse_after" db:"collapse_after"`
	Units           string         `json:"units" db:"units"`
	SortBy          string         `json:"sort_by" db:"sort_by"`
	Aircraft        []AircraftInfo `json:"aircraft,omitempty" db:"aircraft"`
	FetchError      string         `json:"fetch_error,omitempty" db:"fetch_error"`
	LastFetched     int64          `json:"last_fetched" db:"last_fetched"`
	LastUpdatedTime int64          `json:"last_updated_time" db:"last_updated_time"`
}

type AircraftInfo struct {
	ICAO24        string
	Callsign      string
	OriginCountry string
	OnGround      bool
	Altitude      float64
	Velocity      float64
	TrueTrack     float64
	VerticalRate  float64
}
