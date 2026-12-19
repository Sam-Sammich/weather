package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"

	"github.com/joho/godotenv"
)

type Location struct {
	Name    string
	Lat     float64
	Lon     float64
	Country string
}

type WeatherData struct {
	City        string
	Temprature  float64
	FeelsLike   float64
	Humidity    int
	Condition   string
	Description string
	WeatherId   int
}

type weatherApiResponse struct {
	Name string
	Main struct {
		Temp      float64
		FeelsLike float64 `json:"feels_like"`
		Humidity  int
	}
	Weather []struct {
		Id          int
		Main        string
		Description string
	}
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	apiKey := os.Getenv("OPENWEATHER_API_KEY")

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: weather <city>")
		os.Exit(2)
	}
	city := os.Args[1]

	location := GetLocation(city, apiKey)

	weather := GetWeather(location.Lat, location.Lon, apiKey)

	fmt.Printf("\n--- Current Weather ---\n")
	fmt.Printf("City:       %s\n", weather.City)
	fmt.Printf("Condition:  %s %s (%s)\n", GetIconFromId(weather.WeatherId), weather.Condition, weather.Description)
	fmt.Printf("Temprature: %.1f°F\n", weather.Temprature)
	fmt.Printf("Feels Like: %.1f°F\n", weather.FeelsLike)
	fmt.Printf("Humidity:   %.d%%\n", weather.Humidity)
	fmt.Printf("-------------------------\n")

}

func GetIconFromId(id int) string {
	switch {
	case 200 <= id && id < 300:
		// Thunder storm
		return "⛈️"
	case 300 <= id && id < 400:
		// Drizzle
		return "🌧️"
	case 500 <= id && id < 600:
		// Rain
		return "🌧️"
	case 600 <= id && id < 700:
		// Snow
		return "🌨️"
	case 700 <= id && id < 800:
		// Atmosphere
		return "🌫️"
	case id == 800:
		// Clear
		return "☀️"
	case id == 801:
		// Few Clouds
		return "🌤️"
	case id == 802:
		// Scattered Clouds
		return "⛅"
	case id == 803:
		// Broken Clouds
		return "🌥️"
	case id == 804:
		// Overcast Clouds
		return "☁️"
	}
	return "?"
}

func GetLocation(city string, apiKey string) Location {

	u, err := url.Parse("http://api.openweathermap.org/geo/1.0/direct")
	if err != nil {
		log.Fatal(err)
	}
	params := url.Values{}
	params.Add("q", city)
	params.Add("appid", apiKey)
	params.Add("limit", "1")
	u.RawQuery = params.Encode()

	resp, err := http.Get(u.String())
	if err != nil {
		log.Fatal("Network error: ", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("API error: received status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	var locations []Location

	if err := json.Unmarshal(body, &locations); err != nil {
		log.Fatal("JSON parsing error: ", err)
	}
	if len(locations) == 0 {
		fmt.Fprintln(os.Stderr, "City not found")
		os.Exit(1)
	}

	return locations[0]
}

func GetWeather(lat, lon float64, apiKey string) WeatherData {
	u, err := url.Parse("https://api.openweathermap.org/data/2.5/weather")
	if err != nil {
		log.Fatal(err)
	}
	params := url.Values{}
	params.Add("lat", fmt.Sprintf("%f", lat))
	params.Add("lon", fmt.Sprintf("%f", lon))
	params.Add("units", "imperial")
	params.Add("appid", apiKey)
	u.RawQuery = params.Encode()

	resp, err := http.Get(u.String())
	if err != nil {
		log.Fatal("Network error: ", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("API error: recived status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	var apiResp weatherApiResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		log.Fatal("JSON parsing error: ", err)
	}

	data := WeatherData{
		City:        apiResp.Name,
		Temprature:  apiResp.Main.Temp,
		FeelsLike:   apiResp.Main.FeelsLike,
		Humidity:    apiResp.Main.Humidity,
		Condition:   "",
		Description: "",
		WeatherId:   0,
	}
	if len(apiResp.Weather) > 0 {
		data.Condition = apiResp.Weather[0].Main
		data.Description = apiResp.Weather[0].Description
		data.WeatherId = apiResp.Weather[0].Id
	}
	return data
}
