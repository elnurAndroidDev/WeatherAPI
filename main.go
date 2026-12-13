package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/elnurAndroidDev/WeatherAPI/openmeteo"
)

type WeatherProvider interface {
	FindCity(ctx context.Context, name string) (openmeteo.Location, error)
	CurrentWeather(ctx context.Context, lat, lon float64) (openmeteo.Current, error)
}

type server struct {
	weather WeatherProvider
}

func (s *server) healthHandler(w http.ResponseWriter, r *http.Request) {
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
		log.Printf("writing response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *server) weatherHandler(w http.ResponseWriter, r *http.Request) {
	city := r.URL.Query().Get("city")
	if city == "" {
		writeError(w, http.StatusBadRequest, "query parameter 'city' is required")
		return
	}

	loc, err := s.weather.FindCity(r.Context(), city)
	if errors.Is(err, openmeteo.ErrCityNotFound) {
		writeError(w, http.StatusNotFound, "city not found")
		return
	}
	if err != nil {
		log.Printf("find city %q: %v", city, err)
		writeError(w, http.StatusBadGateway, "weather provider unavailable")
		return
	}

	currentWeather, err := s.weather.CurrentWeather(r.Context(), loc.Latitude, loc.Longitude)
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
	srv := &server{weather: openmeteo.NewClient()}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", srv.healthHandler)
	mux.HandleFunc("GET /weather", srv.weatherHandler)

	httpServer := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Println("listening on", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")
	shutdownContext, cancel := context.WithTimeout(context.Background(), 10 * time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownContext); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Println("server stopped")
}
