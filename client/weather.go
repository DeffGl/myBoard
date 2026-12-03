package client

import (
	"log/slog"
	"myBoard/model/out_api"
	"net/http"
	"encoding/json"
)

func GetCity() (out_api.GeocodingResponse, error) {
	cityResponse, err := http.Get("https://geocoding-api.open-meteo.com/v1/search?name=Novosibirsk&count=5&language=ru&format=json")
	if err != nil {
		slog.Error("Не удалось получить информацию о городе")
		return out_api.GeocodingResponse{}, err
	}
	defer cityResponse.Body.Close()
	var geocodingResponse out_api.GeocodingResponse
	err = json.NewDecoder(cityResponse.Body).Decode(&geocodingResponse)

	if err != nil {
		slog.Error("Не удалось прочитать ответ по городу", "err", err)
		return out_api.GeocodingResponse{}, err
	}

	return geocodingResponse, nil
}

func GetWeather() (out_api.OpenMeteoResponse, error) {
	weatherResponse, err := http.Get("https://api.open-meteo.com/v1/forecast?latitude=55.02259&longitude=82.93175&current=temperature_2m,relative_humidity_2m,apparent_temperature,precipitation,weather_code,wind_speed_10m,is_day&daily=weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,apparent_temperature_min,apparent_temperature_max,wind_speed_10m_max&timezone=Asia%2FNovosibirsk&utm_source=chatgpt.com")

	if err != nil {
		slog.Error("Не удалось получить погоду: ", "err", err)
		return out_api.OpenMeteoResponse{}, err
	}

	defer weatherResponse.Body.Close()
	var weather out_api.OpenMeteoResponse
	err = json.NewDecoder(weatherResponse.Body).Decode(&weather)

	if err != nil {
		slog.Error("Не удалось прочитать погоду: ", "err", err)
		return out_api.OpenMeteoResponse{}, err
	}

	return weather, nil
}
