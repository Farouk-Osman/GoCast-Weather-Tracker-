package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type WeatherData struct {
	Name string `json:"name"`
	Weather []struct {
		Description string `json:"description"`
		Icon        string `json:"icon"`
	} `json:"weather"`
	Main struct {
		Temp     float64 `json:"temp"`
		Pressure float64 `json:"pressure"`
		Humidity float64 `json:"humidity"`
	} `json:"main"`
}

func getAPIKey() (string, error) {
	// try the canonical environment variable first (common in CI/containers)
	if k := strings.TrimSpace(os.Getenv("OpenWeatherMapApiKey")); k != "" {
		return k, nil
	}

	// try the older/file-based env name (kept for backwards compatibility)
	if k := strings.TrimSpace(os.Getenv("OpenWeatherMapApiKey")); k != "" {
		return k, nil
	}

	// fallback: try reading .apiConfig in the working directory
	if k, err := loadAPIKeyFromFile(".apiConfig"); err == nil && k != "" {
		return k, nil
	}

	return "", fmt.Errorf("OpenWeatherMap API key not found: set OPENWEATHERMAP_API_KEY or create a .apiConfig file")
}

// loadAPIKeyFromFile reads .apiConfig and returns the OpenWeatherMapApiKey value.
func loadAPIKeyFromFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var data struct {
		OpenWeatherMapApiKey string `json:"OpenWeatherMapApiKey"`
	}
	if err := json.Unmarshal(b, &data); err != nil {
		return "", err
	}
	return strings.TrimSpace(data.OpenWeatherMapApiKey), nil
}

func hello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, World!"))
}

func query(city string) (WeatherData, error) {
	apiKey, err := getAPIKey()
	if err != nil {
		return WeatherData{}, err
	}

	// Ensure city is provided
	if strings.TrimSpace(city) == "" {
		city = "Cairo"
	}

	// Build URL with escaped city, include units=metric for Celsius
	q := url.QueryEscape(city)
	url := "http://api.openweathermap.org/data/2.5/weather?q=" + q + "&appid=" + apiKey + "&units=metric"
	resp, err := http.Get(url)
	if err != nil {
		return WeatherData{}, err
	}
	defer resp.Body.Close()

	// handle non-200 responses with a helpful error message
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return WeatherData{}, fmt.Errorf("OpenWeatherMap API error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var weatherData WeatherData
	if err := json.NewDecoder(resp.Body).Decode(&weatherData); err != nil {
		return WeatherData{}, err
	}

	return weatherData, nil
}

func main() {
	// serve static frontend files from ./frontend
	fs := http.FileServer(http.Dir("./frontend"))
	http.Handle("/", fs)

	http.HandleFunc("/hello", hello)
	http.HandleFunc("/weather",
		func(w http.ResponseWriter, r *http.Request) {
			city := r.URL.Query().Get("city")
			city = strings.TrimSpace(city)

			data, err := query(city)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(data)
		})

	// Port can be configured with the PORT or SERVER_PORT environment variable
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = strings.TrimSpace(os.Getenv("SERVER_PORT"))
	}
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("starting server on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}


