package gasprice

type GasPriceData struct {
	NetworksCSV string      `json:"networks_csv" db:"networks_csv"`
	Prices      []NetworkGP `json:"prices" db:"prices"`
	FetchError  string      `json:"fetch_error,omitempty" db:"fetch_error"`
	LastUpdatedTime int64 `json:"last_updated_time" db:"last_updated_time"`
}

type NetworkGP struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ClassName string `json:"class_name"`
	LowFee    FeeTier `json:"low_fee"`
	NormalFee FeeTier `json:"normal_fee"`
	HighFee   FeeTier `json:"high_fee"`
	Unit string `json:"unit"`
}

type FeeTier struct {
	Fee          string `json:"fee"`
	UsdCost      string `json:"usd_cost"`
	TimeEstimate string `json:"time_estimate"`
}
