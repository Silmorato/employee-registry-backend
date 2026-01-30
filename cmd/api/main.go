package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"empleadas-api/internal/config"
	"empleadas-api/internal/storage"

	"github.com/joho/godotenv"
)

func main() {
	if os.Getenv("ENV") != "prod" {
		_ = godotenv.Load()
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := storage.NewDatabase(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := BuildApp(db)

	log.Println("API escuchando en", cfg.HTTPAddr)
	log.Fatal(http.ListenAndServe(cfg.HTTPAddr, app.Router))
}
