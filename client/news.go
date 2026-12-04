package client

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"myBoard/model/out_api"
	"net/http"
	"sync"
	"context"
)

func GetTopNews(ctx context.Context) ([]int, error) {

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://hacker-news.firebaseio.com/v0/topstories.json", nil)

	if err != nil {
		slog.Error("Не удалось сформировать запрос на получения топа новостей", "err", err)
		return []int{}, err
	}

	newsResponse, err := http.DefaultClient.Do(req)

	if err != nil {
		slog.Error("Не удалось получить идентификаторы топ историй", "err", err)
		return []int{}, err
	}

	defer newsResponse.Body.Close()

	var ids []int

	if err = json.NewDecoder(newsResponse.Body).Decode(&ids); err != nil {
		slog.Error("Не удалось преобразовать идентфикаторы топ историй", "err", err)
		return []int{}, err
	}
	
	return ids, nil
}

func GetNewsItem(ctx context.Context, id int, ch chan <- out_api.News, wg *sync.WaitGroup) {

	defer wg.Done()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://hacker-news.firebaseio.com/v0/item/%d.json", id), nil)
	
	if err != nil {
		slog.Error(fmt.Sprintf("Не удалось сформировать запрос по id: %d", id), "err", err)
		return 
	}
	
	newsItemResponse, err := http.DefaultClient.Do(req)

	if err != nil {
		slog.Error(fmt.Sprintf("Не удалось получить данные по id: %d", id), "err", err)
		return 
	}

	defer newsItemResponse.Body.Close()
	
	var newsItem out_api.News
	
	if err = json.NewDecoder(newsItemResponse.Body).Decode(&newsItem); err != nil{
		slog.Error(fmt.Sprintf("Не удалось раскодировать данные по id: %d", id), "err", err)
		return 
	}


	ch <- newsItem
}