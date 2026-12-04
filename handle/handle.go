package handle

import (
	"context"
	"encoding/json"
	"log/slog"
	"myBoard/client"
	"myBoard/mapper"
	"myBoard/model/in_api"
	"myBoard/model/out_api"
	"net/http"
	"sync"
	"time"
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

func GetNews(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	ids, err := client.GetTopNews(ctx)

	if err != nil {
		slog.Error("Не удалось получить информацию о топе новостей", "err", err)
		return
	}

	var wg sync.WaitGroup
	ch := make(chan out_api.News, len(ids))

	for _, v := range ids {
		wg.Add(1)
		go client.GetNewsItem(ctx, v, ch, &wg)
	}

	go func(){
		wg.Wait()
		close(ch)
	}()

	mappedNews := make([] in_api.News, 0, len(ids))
	
	for news := range ch {
		mappedNews = append(mappedNews, mapper.ToNews(&news))
	}

	w.Header().Set(HeaderContentType, MIMEApplicationJSON)
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(mappedNews)

}
