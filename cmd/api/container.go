package main

import (
	"net/http"

	"empleadas-api/internal/storage"
	"empleadas-api/internal/usecase"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	Router http.Handler
}

func BuildApp(db *pgxpool.Pool) *App {
	// Stores (adapters)
	shiftStore := storage.NewShiftStore(db)
	reportsStore := storage.NewReportsStore(db)

	// Services (usecases)
	shiftSvc := usecase.NewShiftService(shiftStore)
	reportsSvc := usecase.NewReportsService(reportsStore)

	// Handlers (http)
	shiftHandler := NewShiftHandler(shiftSvc)
	reportsHandler := NewReportsHandler(reportsSvc)

	// Router
	router := NewRouter(shiftHandler, reportsHandler)

	return &App{Router: router}
}
