package handle

import (
	"encoding/json"
	"log/slog"
	"myBoard/client"
	"myBoard/mapper"
	"net/http"
	
)

const (
	HeaderContentType   = "Content-Type"
	MIMEApplicationJSON = "application/json"
)

func GetForecast(w http.ResponseWriter, r *http.Request) {

	geocodingResponse, err := client.GetCity()

	if err != nil {
		slog.Error("Не удалось получить данны о городе: ", "err", err)
		return
	}

	weather, err := client.GetWeather()

	if err != nil {
		slog.Error("Не удалось получить данные о погоде: ", "err", err)
		return
	}

	forecast := mapper.ToForecast(&geocodingResponse.Cities[0], &weather)

	w.Header().Set(HeaderContentType, MIMEApplicationJSON)
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(forecast)

}
