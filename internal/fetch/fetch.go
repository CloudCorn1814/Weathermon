package fetch

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"Weathermon/internal/repository"
)

func WeatherQuery(lat, lon float64) (string, error) {

	apiKey := os.Getenv("OPENWEATHER_APITOKEN")

	resp, err := http.Get(fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?units=metric&lang=ru&lat=%f&lon=%f&appid=%s", lat, lon, apiKey))
	if err != nil {
		return "", fmt.Errorf("invalid resp: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("invalid body: %v", err)
	}

	w := repository.WeatherData{}

	err = json.Unmarshal(body, &w)
	if err != nil {
		return "", fmt.Errorf("internal error: %v", err)
	}

	weather := fmt.Sprintf("Ваши координаты: %.1f° широты, %.1f° долготы! На улице: %s! Температура: %.1f°C, ощущается как %.1f°C!", w.Coord.Lat, w.Coord.Lon, w.Weather[0].Description, w.Main.Temp, w.Main.FeelsLike)

	return weather, nil
}
