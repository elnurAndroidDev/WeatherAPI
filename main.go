package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/elnurAndroidDev/WeatherAPI/openmeteo"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status": "ok"}`))
}

type weatherResponse struct {
	City        string  `json:"city"`
	Country     string  `json:"country"`
	Temperature float64 `json:"temperature_c"`
	WindSpeed   float64 `json:"wind_speed_kmh"`
	WeatherCode int     `json:"weather_code"`
	Time        string  `json:"time"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writing response: %w", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func weatherHandler(w http.ResponseWriter, r *http.Request) {
	city := r.URL.Query().Get("city")
	if city == "" {
		writeError(w, http.StatusBadRequest, "query parameter 'city' is required")
		return
	}

	loc, err := openmeteo.FindCity(city)
	if errors.Is(err, openmeteo.ErrCityNotFound) {
		writeError(w, http.StatusNotFound, "city not found")
		return
	}
	if err != nil {
		log.Printf("find city %q: %v", city, err)
		writeError(w, http.StatusBadGateway, "weather provider unavailable")
		return
	}

	currentWeather, err := openmeteo.CurrentWeather(loc.Latitude, loc.Longitude)
	if err != nil {
		log.Printf("get weather for lat=%v lon=%v: %v", loc.Latitude, loc.Longitude, err)
		writeError(w, http.StatusBadGateway, "weather provider unavailable")
		return
	}

	writeJSON(w, http.StatusOK, weatherResponse{
		City:        loc.Name,
		Country:     loc.Country,
		Temperature: currentWeather.Temperature,
		WindSpeed:   currentWeather.WindSpeed,
		WeatherCode: currentWeather.WeatherCode,
		Time:        currentWeather.Time,
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /weather", weatherHandler)

	log.Println("listening on :8080")
	err := http.ListenAndServe(":8080", mux)
	log.Fatal(err)
}
