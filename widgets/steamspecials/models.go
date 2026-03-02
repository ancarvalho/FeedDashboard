package steamspecials


type SteamSpecialsData struct {
	CountryCode   string               `json:"country_code" db:"country_code"`
	TrackedGames  map[string]int64     `json:"tracked_games" db:"tracked_games"`
	Limit         int                  `json:"limit" db:"limit"`
	Style         string               `json:"style" db:"style"`
	Items         []GameInfo           `json:"items" db:"items"`
	FetchError    string               `json:"fetch_error,omitempty" db:"fetch_error"`
	LastFetchedAt int64                `json:"last_fetched_at" db:"last_fetched_at"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type GameInfo struct {
	ID                int       `json:"id"`
	Name              string    `json:"name"`
	URL               string    `json:"url"`
	ImageURL          string    `json:"image_url"`
	DiscountPercent   int       `json:"discount_percent"`
	OriginalPrice     string    `json:"original_price"`
	FinalPrice        string    `json:"final_price"`
	Currency          string    `json:"currency"`
	DiscountExpiresAt int64     `json:"discount_expires_at"`
	WindowsAvailable  bool      `json:"windows_available"`
	MacAvailable      bool      `json:"mac_available"`
	LinuxAvailable    bool      `json:"linux_available"`
}

type apiResponse struct {
	Specials struct {
		Items []apiItem `json:"items"`
	} `json:"specials"`
}

type apiItem struct {
	ID                 int    `json:"id"`
	Name               string `json:"name"`
	DiscountPercent    int    `json:"discount_percent"`
	OriginalPrice      int    `json:"original_price"`
	FinalPrice         int    `json:"final_price"`
	Currency           string `json:"currency"`
	LargeCapsuleImage  string `json:"large_capsule_image"`
	WindowsAvailable   bool   `json:"windows_available"`
	MacAvailable       bool   `json:"mac_available"`
	LinuxAvailable     bool   `json:"linux_available"`
	DiscountExpiration int64  `json:"discount_expiration"`
}
