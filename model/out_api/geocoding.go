package out_api

type GeocodingResponse struct {
	Cities []CityInfo `json:"results"`
}

type CityInfo struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Elevation   float64 `json:"elevation"`
	FeatureCode string  `json:"feature_code"`
	CountryCode string  `json:"country_code"`
	Admin1Id    int     `json:"admin1_id"`
	Admin2Id    int     `json:"admin2_id"`
	TimeZone    string  `json:"timezone"`
	Population  int     `json:"population"`
	CountryId   int     `json:"country_id"`
	Country     string  `json:"country"`
	Admin1      string  `json:"admin1"`
	Admin2      string  `json:"admin2"`
}
