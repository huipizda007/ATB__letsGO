package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"
)

func main() {
	cfg, err := LoadConfig(".")
	if err != nil {
		log.Fatal("Не вдалося завантажити конфіг: ", err)
	}

	runDBMigration("file://db/migrations", cfg.DBSource)

	db, err := sql.Open("postgres", cfg.DBSource)
	if err != nil {
		log.Fatal("Не вдалося підключитися до бази: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("База даних недоступна: ", err)
	}
	log.Println("Успішно підключено до PostgreSQL")

	repo := NewFruitRepository(db)
	handler := NewFruitHandler(repo)

	r := chi.NewRouter()
	r.Use(middleware.Logger) 

	r.Route("/fruits", func(r chi.Router) {
		r.Post("/", handler.CreateFruit)
		r.Get("/", handler.GetAllFruits)
		r.Get("/{id}", handler.GetFruitByID) 
		r.Put("/{id}", handler.UpdateFruit) 
		r.Patch("/{id}/price", handler.UpdateFruitPrice)
		r.Patch("/{id}/stock", handler.UpdateFruitStock)
		r.Delete("/{id}", handler.DeleteFruit)
	})

	log.Printf("АТБ Сервер запущено на порту %s", cfg.ServerAddress)
	if err := http.ListenAndServe(cfg.ServerAddress, r); err != nil {
		log.Fatal("Помилка запуску сервера: ", err)
	}
}