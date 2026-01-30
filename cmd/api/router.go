package main

import "net/http"

func NewRouter(shiftHandler *ShiftHandler, reportsHandler *ReportsHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("/db/ping", shiftHandler.PingDB)
	mux.HandleFunc("/shifts/check-in", shiftHandler.CheckIn)
	mux.HandleFunc("/shifts/check-out", shiftHandler.CheckOut)

	mux.HandleFunc("/reports/daily", reportsHandler.Daily)
	mux.HandleFunc("/reports/weekly", reportsHandler.Weekly)
	return mux
}
