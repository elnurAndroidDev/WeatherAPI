package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/elnurAndroidDev/WeatherAPI/openmeteo"
)

type fakeWeather struct {
	loc openmeteo.Location
	cur openmeteo.Current
	err error
}

func (f fakeWeather) FindCity(ctx context.Context, name string) (openmeteo.Location, error) {
	return f.loc, f.err
}

func (f fakeWeather) CurrentWeather(ctx context.Context, lat, lon float64) (openmeteo.Current, error) {
	return f.cur, nil
}

func TestWeatherHandler(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		fake       fakeWeather
		wantStatus int
	}{
		{"ok", "/weather?city=Tashkent", fakeWeather{loc: openmeteo.Location{Name: "Tashkent"}}, http.StatusOK},
		{"missing city", "/weather", fakeWeather{}, http.StatusBadRequest},
		{"unknown city", "/weather?city=qwzx", fakeWeather{err: openmeteo.ErrCityNotFound}, http.StatusNotFound},
		{"provider down", "/weather?city=Tashkent", fakeWeather{err: errors.New("boom")}, http.StatusBadGateway},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &server{weather: tt.fake}
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			rec := httptest.NewRecorder()

			s.weatherHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d; body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}
