// Точка входа: открывает хранилище, собирает маршруты и запускает HTTP-сервер.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"rpg/internal/api"
	"rpg/internal/store"
	"rpg/web"
)

func main() {
	addr := flag.String("addr", ":8080", "адрес, на котором слушает сервер")
	dataPath := flag.String("data", "data/players.json", "путь к файлу с данными игроков")
	flag.Parse()

	st, err := store.Open(*dataPath)
	if err != nil {
		log.Fatalf("не удалось открыть хранилище: %v", err)
	}
	static, err := web.Static()
	if err != nil {
		log.Fatalf("не удалось загрузить интерфейс: %v", err)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           api.New(st).Routes(static),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("RPG запущена на %s (данные: %s)", *addr, *dataPath)
	log.Fatal(srv.ListenAndServe())
}
