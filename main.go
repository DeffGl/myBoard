package main

import (
	"log/slog"
	"myBoard/handle"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/weather", handle.GetForecast)
	mux.HandleFunc("GET /api/v1/news", handle.GetNews)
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
