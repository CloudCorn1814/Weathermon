package fetch

import (
	"Weathermon/internal/repository"
	"fmt"
)

func WrapResponse(w repository.WeatherData) string {
	weather := fmt.Sprintf("Ваши координаты: %.1f° широты, %.1f° долготы! На улице: %s! Температура: %.1f°C, ощущается как %.1f°C!", w.Coord.Lat, w.Coord.Lon, w.Weather[0].Description, w.Main.Temp, w.Main.FeelsLike)
	return weather
}
