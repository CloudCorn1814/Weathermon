package repository

type WeatherData struct {
	Coord   CoordInfo     `json:"coord"`
	Weather []WeatherInfo `json:"weather"`
	Main    MainInfo      `json:"main"`
}

type CoordInfo struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type WeatherInfo struct {
	Main        string `json:"main"`
	Description string `json:"description"`
}

type MainInfo struct {
	Temp      float32 `json:"temp"`
	FeelsLike float32 `json:"feels_like"`
}
