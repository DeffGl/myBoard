package main

import (
	"encoding/json"
	"log/slog"
	"myBoard/OMeteo"
	"net/http"
	"os"
)

const (
	HeaderContentType   = "Content-Type"
	MIMEApplicationJSON = "application/json"
)

type WeatherResponse struct {
	Location Location        `json:"location"`
	Current  Current         `json:"current"`
	Forecast []DailyForecast `json:"forecast"`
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
}

type DailyForecast struct {
	Date                     string
	TemperatureMin           float64 `json:"temperature_min"`
	TemperatureMax           float64 `json:"temperature_max"`
	FeelsLikeMin             float64 `json:"feels_like_min"`
	FeelsLikeMax             float64 `json:"feels_like_max"`
	PrecipitationProbability int     `json:"precipitation_probability"`
	WindSpeedMax             float64 `json:"wind_speed_max"`
	WeatherCode              int     `json:"weather_code"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", getForecast)
	slog.Info("Сервис запущен на порту: " + port)
	err := http.ListenAndServe(":"+port, mux)
	if err != nil {
		slog.Info("Ошибка при запуске сервиса")
		return
	}
}

func getForecast(w http.ResponseWriter, r *http.Request) {

	geocodingResponse, err := getCity()

	if err != nil {
		slog.Error("Не удалось получить данные о городе: ", "err", err)
		return
	}

	weather, err := getWeather()

	if err != nil {
		slog.Error("Не удалось получить данные о погоде: ", "err", err)
		return
	}

	forecast := toForecast(&geocodingResponse.Results[0], &weather)

	w.Header().Set(HeaderContentType, MIMEApplicationJSON)
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(forecast)

}

func toForecast(results *OMeteo.City, weather *OMeteo.Weather) WeatherResponse {
	weatherResponse := WeatherResponse{
		Location: Location{
			City:      results.Name,
			Country:   results.Country,
			Latitude:  results.Latitude,
			Longitude: results.Longitude,
			Timezone:  results.TimeZone,
		},
		Current: Current{
			Temperature:   weather.Current.Temperature2M,
			FeelsLike:     weather.Current.ApparentTemperature,
			Humidity:      weather.Current.RelativeHumidity2M,
			WindSpeed:     weather.Current.WindSpeed10M,
			Precipitation: weather.Current.Precipitation,
			WeatherCode:   weather.Current.WeatherCode,
		},
	}

	forecast := make([]DailyForecast, len(weather.Daily.Time))

	for i := range forecast {
		forecast[i] = DailyForecast{
			Date:                     weather.Daily.Time[i],
			TemperatureMin:           weather.Daily.Temperature2MMin[i],
			TemperatureMax:           weather.Daily.Temperature2MMin[i],
			PrecipitationProbability: weather.Daily.PrecipitationProbabilityMax[i],
			WeatherCode:              weather.Daily.WeatherCode[i],
		}
	}

	weatherResponse.Forecast = forecast

	return weatherResponse
}

func getCity() (OMeteo.GeocodingResponse, error) {
	cityResponse, err := http.Get("https://geocoding-api.open-meteo.com/v1/search?name=Novosibirsk&count=5&language=ru&format=json")
	if err != nil {
		slog.Error("Не удалось получить информацию о городе")
		return OMeteo.GeocodingResponse{}, err
	}
	defer cityResponse.Body.Close()
	var geocodingResponse OMeteo.GeocodingResponse
	err = json.NewDecoder(cityResponse.Body).Decode(&geocodingResponse)

	if err != nil {
		slog.Error("Не удалось прочитать ответ по городу", "err", err)
		return OMeteo.GeocodingResponse{}, err
	}

	return geocodingResponse, nil
}

func getWeather() (OMeteo.Weather, error) {
	weatherResponse, err := http.Get("https://api.open-meteo.com/v1/forecast?latitude=55.02259&longitude=82.93175&current=temperature_2m,relative_humidity_2m,apparent_temperature,precipitation,weather_code,wind_speed_10m&daily=weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max&timezone=Asia%2FNovosibirsk&utm_source=chatgpt.com")

	if err != nil {
		slog.Error("Не удалось получить погоду: ", "err", err)
		return OMeteo.Weather{}, err
	}

	defer weatherResponse.Body.Close()
	var weather OMeteo.Weather
	err = json.NewDecoder(weatherResponse.Body).Decode(&weather)

	if err != nil {
		slog.Error("Не удалось прочитать погоду: ", "err", err)
		return OMeteo.Weather{}, err
	}

	return weather, nil
}
