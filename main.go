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
	CurrentUnits CurrentUnits    `json:"current_units"`
	DailyUnits   DailyUnits      `json:"daily_units"`
	Location     Location        `json:"location"`
	Current      Current         `json:"current"`
	Forecast     []DailyForecast `json:"forecast"`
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

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/weather", getForecast)

	mux.Handle("/web/", http.StripPrefix("/web/", http.FileServer(http.Dir("./web"))))

	mux.HandleFunc("GET /web", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/web/", http.StatusPermanentRedirect)
	})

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
		CurrentUnits: CurrentUnits{
			Time:                weather.CurrentUnits.Time,
			Interval:            weather.CurrentUnits.Interval,
			Temperature2M:       weather.CurrentUnits.Temperature2M,
			RelativeHumidity2M:  weather.CurrentUnits.RelativeHumidity2M,
			ApparentTemperature: weather.CurrentUnits.ApparentTemperature,
			Precipitation:       weather.CurrentUnits.Precipitation,
			WeatherCode:         weather.CurrentUnits.WeatherCode,
			WindSpeed10M:        weather.CurrentUnits.WindSpeed10M,
			IsDay:               weather.CurrentUnits.IsDay,
		},
		DailyUnits: DailyUnits{
			Time:                        weather.DailyUnits.Time,
			WeatherCode:                 weather.DailyUnits.WeatherCode,
			Temperature2MMax:            weather.DailyUnits.Temperature2MMax,
			Temperature2MMin:            weather.DailyUnits.Temperature2MMin,
			PrecipitationProbabilityMax: weather.DailyUnits.PrecipitationProbabilityMax,
			ApparentTemperatureMin:      weather.DailyUnits.ApparentTemperatureMin,
			ApparentTemperatureMax:      weather.DailyUnits.ApparentTemperatureMax,
			WindSpeed10MMax:             weather.DailyUnits.WindSpeed10MMax,
		},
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
			IsDay:         weather.Current.IsDay,
		},
	}

	forecast := make([]DailyForecast, len(weather.Daily.Time))

	for i := range forecast {
		forecast[i] = DailyForecast{
			Date:                     weather.Daily.Time[i],
			TemperatureMin:           weather.Daily.Temperature2MMin[i],
			TemperatureMax:           weather.Daily.Temperature2MMax[i],
			FeelsLikeMin:             weather.Daily.ApparentTemperatureMin[i],
			FeelsLikeMax:             weather.Daily.ApparentTemperatureMax[i],
			PrecipitationProbability: weather.Daily.PrecipitationProbabilityMax[i],
			WindSpeedMax:             weather.Daily.WindSpeed10MMax[i],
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
	weatherResponse, err := http.Get("https://api.open-meteo.com/v1/forecast?latitude=55.02259&longitude=82.93175&current=temperature_2m,relative_humidity_2m,apparent_temperature,precipitation,weather_code,wind_speed_10m,is_day&daily=weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,apparent_temperature_min,apparent_temperature_max,wind_speed_10m_max&timezone=Asia%2FNovosibirsk&utm_source=chatgpt.com")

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
