package openmeteo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Client struct {
	httpClient   *http.Client
	geocodingURL string
	forecastURL  string
}

func NewClient() *Client {
	return &Client{
		httpClient:   &http.Client{Timeout: 10 * time.Second},
		geocodingURL: "https://geocoding-api.open-meteo.com/v1/search",
		forecastURL:  "https://api.open-meteo.com/v1/forecast",
	}
}

var ErrCityNotFound = errors.New("city not found")

type Location struct {
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type geocodeResponse struct {
	Results []Location `json:"results"`
}

func (c *Client) FindCity(ctx context.Context, name string) (Location, error) {
	params := url.Values{}
	params.Set("name", name)
	params.Set("count", "1")
	u := c.geocodingURL + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Location{}, fmt.Errorf("creating geocoding request: %w", err)
	}
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Location{}, fmt.Errorf("geocoding request: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Location{}, fmt.Errorf("geocoding: unexpected status %d", resp.StatusCode)
	}

	var data geocodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return Location{}, fmt.Errorf("decoding geocoding response: %w", err)
	}
	if len(data.Results) == 0 {
		return Location{}, ErrCityNotFound
	}

	return data.Results[0], nil
}

type Current struct {
	Time        string  `json:"time"`
	Temperature float64 `json:"temperature_2m"`
	WindSpeed   float64 `json:"wind_speed_10m"`
	WeatherCode int     `json:"weather_code"`
}

type forecastResponse struct {
	Current Current `json:"current"`
}

func (c *Client) CurrentWeather(ctx context.Context, lat, lon float64) (Current, error) {
	params := url.Values{}
	params.Set("timezone", "auto")
	params.Set("latitude", strconv.FormatFloat(lat, 'f', 4, 64))
	params.Set("longitude", strconv.FormatFloat(lon, 'f', 4, 64))
	params.Set("current", "temperature_2m,wind_speed_10m,weather_code")
	u := c.forecastURL + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Current{}, fmt.Errorf("creating forecast request: %w", err)
	}
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Current{}, fmt.Errorf("forecast request: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Current{}, fmt.Errorf("forecast: unexpected status %d", resp.StatusCode)
	}

	var data forecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return Current{}, fmt.Errorf("decoding forecast response: %w", err)
	}
	return data.Current, nil
}
