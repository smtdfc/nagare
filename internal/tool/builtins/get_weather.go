package builtins

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

type GetWeatherInput struct {
	City string `json:"city" jsonschema_description:"City name to look up, for example Hanoi"`
}

type weatherForecast struct {
	Current struct {
		TempC      float64 `json:"temperature_2m"`
		FeelsLikeC float64 `json:"apparent_temperature"`
		RelHum     int     `json:"relative_humidity_2m"`
	} `json:"current"`
	WeatherCode int `json:"weather_code"`
	PressureMsa int `json:"pressure_msl"`
}

type citySearchResult struct {
	Results []struct {
		Name string  `json:"name"`
		Lat  float64 `json:"latitude"`
		Lon  float64 `json:"longitude"`
	} `json:"results"`
}

type GetWeatherOutput struct {
	City        string  `json:"city"`
	TempC       float64 `json:"temp_c"`
	FeelsC      float64 `json:"feels_like_c"`
	PressureMsa int     `json:"pressure_msa"`
	Humidity    int     `json:"humidity"`
	Weather     string  `json:"weather"`
}

func getJSON(url string, out any) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("weather: unexpected status %d", resp.StatusCode)
	}
	return json.Unmarshal(data, out)
}

var GetWeatherTool = DefineTool(
	"get_weather",
	"Gets the current weather for a city",
	func(_ context.Context, input *GetWeatherInput) (GetWeatherOutput, error) {
		city := strings.TrimSpace(input.City)
		if city == "" {
			return GetWeatherOutput{}, fmt.Errorf("weather: empty city")
		}

		searchURL := "https://geocoding-api.open-meteo.com/v1/search?name=" + url.QueryEscape(city) + "&count=1"
		var search citySearchResult
		if err := getJSON(searchURL, &search); err != nil {
			return GetWeatherOutput{}, err
		}
		if len(search.Results) == 0 {
			return GetWeatherOutput{}, fmt.Errorf("weather: city %q not found", city)
		}
		place := search.Results[0]

		forecastURL := fmt.Sprintf(
			"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,apparent_temperature,relative_humidity_2m,weather_code,pressure_msl",
			place.Lat, place.Lon,
		)
		var fc weatherForecast
		if err := getJSON(forecastURL, &fc); err != nil {
			return GetWeatherOutput{}, err
		}

		return GetWeatherOutput{
			City:        place.Name,
			TempC:       fc.Current.TempC,
			FeelsC:      fc.Current.FeelsLikeC,
			PressureMsa: fc.PressureMsa,
			Humidity:    fc.Current.RelHum,
			Weather:     weatherDescription(fc.WeatherCode),
		}, nil
	},
	[]base.ToolCategory{base.Weather},
)

func weatherDescription(code int) string {
	descriptions := map[int]string{
		0:  "clear",
		1:  "mostly clear",
		2:  "partly cloudy",
		3:  "overcast",
		45: "fog",
		48: "depositing rime fog",
		51: "light drizzle",
		53: "moderate drizzle",
		55: "dense drizzle",
		61: "light rain",
		63: "moderate rain",
		65: "heavy rain",
		71: "light snow",
		73: "moderate snow",
		75: "heavy snow",
		80: "light showers",
		81: "moderate showers",
		82: "violent showers",
		95: "thunderstorm",
		96: "thunderstorm with hail",
		99: "thunderstorm with heavy hail",
	}
	if desc, ok := descriptions[code]; ok {
		return desc
	}
	return "unknown"
}
