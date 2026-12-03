package in_api

type WeatherResponse struct {
	CurrentUnits CurrentUnits    `json:"current_units"`
	DailyUnits   DailyUnits      `json:"daily_units"`
	Location     Location        `json:"location"`
	Current      Current         `json:"current"`
	Forecast     []DailyForecast `json:"forecast"`
}

type CurrentUnits struct {
	Time                string `json:"time"`
	Interval            string `json:"interval"`
	Temperature2M       string `json:"temperature_2m"`
	RelativeHumidity2M  string `json:"relative_humidity_2m"`
	ApparentTemperature string `json:"apparent_temperature"`
	Precipitation       string `json:"precipitation"`
	WeatherCode         string `json:"weather_code"`
	WindSpeed10M        string `json:"wind_speed_10m"`
	IsDay               string `json:"is_day"`
}

type DailyUnits struct {
	Time                        string `json:"time"`
	WeatherCode                 string `json:"weather_code"`
	Temperature2MMax            string `json:"temperature_2m_max"`
	Temperature2MMin            string `json:"temperature_2m_min"`
	PrecipitationProbabilityMax string `json:"precipitation_probability_max"`
	ApparentTemperatureMin      string `json:"apparent_temperature_min"`
	ApparentTemperatureMax      string `json:"apparent_temperature_max"`
	WindSpeed10MMax             string `json:"wind_speed_10m_max"`
}

type Location struct {
	City      string  `json:"city"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}

type Current struct {
	Temperature   float64 `json:"temperature"`
	FeelsLike     float64 `json:"feels_like"`
	Humidity      int     `json:"humidity"`
	WindSpeed     float64 `json:"wind_speed"`
	Precipitation float64 `json:"precipitation"`
	WeatherCode   int     `json:"weather_code"`
	IsDay         int     `json:"is_day"`
}

type DailyForecast struct {
	Date                     string  `json:"date"`
	TemperatureMin           float64 `json:"temperature_min"`
	TemperatureMax           float64 `json:"temperature_max"`
	FeelsLikeMin             float64 `json:"feels_like_min"`
	FeelsLikeMax             float64 `json:"feels_like_max"`
	PrecipitationProbability int     `json:"precipitation_probability"`
	WindSpeedMax             float64 `json:"wind_speed_max"`
	WeatherCode              int     `json:"weather_code"`
}