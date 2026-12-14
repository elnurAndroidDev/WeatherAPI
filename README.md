# WeatherAPI

A small HTTP service written in Go that returns the current weather for a city. It looks the city up with the [Open-Meteo](https://open-meteo.com/) geocoding API, then fetches current conditions from the Open-Meteo forecast API. No API key is required.

## Features

- `GET /weather?city=<name>` returns current temperature, wind speed and weather code as JSON
- `GET /health` is a liveness check
- Standard library only, with no third-party dependencies
- HTTP server timeouts and a 10-second timeout on upstream requests
- Graceful shutdown on `SIGINT` / `SIGTERM`
- The weather provider sits behind an interface, so handlers are tested with a fake

## Requirements

- Go 1.26 or newer (see `go.mod`)
- Internet access to reach Open-Meteo

## Getting started

```sh
git clone https://github.com/elnurAndroidDev/WeatherAPI.git
cd WeatherAPI
go run .
```

The server listens on `:8080`. Stop it with `Ctrl+C`. It will finish in-flight requests, waiting up to 10 seconds, before exiting.

To build a binary:

```sh
go build -o weatherapi .
./weatherapi
```

## API

### `GET /health`

```sh
curl http://localhost:8080/health
```

```json
{"status": "ok"}
```

### `GET /weather`

| Parameter | Required | Description |
|-----------|----------|-------------|
| `city`    | yes      | City name, e.g. `Tashkent` |

```sh
curl "http://localhost:8080/weather?city=Tashkent"
```

```json
{
  "city": "Tashkent",
  "country": "Uzbekistan",
  "temperature_c": 18.4,
  "wind_speed_kmh": 7.2,
  "weather_code": 1,
  "time": "2026-12-14T15:00"
}
```

The values above are illustrative.

| Field            | Description |
|------------------|-------------|
| `city`           | Name of the matched city |
| `country`        | Country of the matched city |
| `temperature_c`  | Temperature at 2 m, in °C |
| `wind_speed_kmh` | Wind speed at 10 m, in km/h |
| `weather_code`   | WMO weather interpretation code ([reference](https://open-meteo.com/en/docs#weathervariables)) |
| `time`           | Observation time in the city's local timezone |

Only the first geocoding match is used, so ambiguous names resolve to whatever Open-Meteo ranks first.

#### Errors

Errors are returned as JSON, such as `{"error": "city not found"}`.

| Status | Meaning |
|--------|---------|
| `400 Bad Request` | The `city` parameter is missing |
| `404 Not Found` | No city matched the given name |
| `502 Bad Gateway` | Open-Meteo failed or returned an unexpected response |

## Project structure

```
.
├── main.go                 # HTTP server, handlers, graceful shutdown
├── main_test.go            # Handler tests using a fake weather provider
└── openmeteo/
    └── openmeteo.go        # Open-Meteo client (geocoding + current weather)
```

## Testing

```sh
go test ./...
```

## Configuration

The listen address (`:8080`) and the timeouts are currently hard-coded in `main.go`.

## Data source

Weather data comes from [Open-Meteo](https://open-meteo.com/). Its free API is intended for non-commercial use, so check their [terms](https://open-meteo.com/en/terms) before using this service in production.
