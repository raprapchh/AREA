package connectors

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type WeatherConnector struct {
	APIKey string
}

func NewWeatherConnector(apiKey string) *WeatherConnector {
	return &WeatherConnector{APIKey: apiKey}
}

type WeatherData struct {
	Weather []struct {
		Main        string `json:"main"`
		Description string `json:"description"`
	} `json:"weather"`
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		Humidity  int     `json:"humidity"`
	} `json:"main"`
	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`
	Clouds struct {
		All int `json:"all"`
	} `json:"clouds"`
	Name string `json:"name"`
	Sys  struct {
		Country string `json:"country"`
	} `json:"sys"`
}

// GetWeatherByCity récupère les données météo pour une ville
func (w *WeatherConnector) GetWeatherByCity(city string) (*WeatherData, error) {
	baseURL := "https://api.openweathermap.org/data/2.5/weather"
	params := url.Values{}
	params.Add("q", city)
	params.Add("appid", w.APIKey)
	params.Add("units", "metric")
	params.Add("lang", "fr")
	fullURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	resp, err := http.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch weather data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("weather API returned status %d: %s", resp.StatusCode, string(body))
	}

	var weatherData WeatherData
	if err := json.NewDecoder(resp.Body).Decode(&weatherData); err != nil {
		return nil, fmt.Errorf("failed to decode weather data: %w", err)
	}
	return &weatherData, nil
}

// CheckTemperatureThreshold vérifie si la température dépasse un seuil
func (w *WeatherConnector) CheckTemperatureThreshold(city string, threshold float64, condition string) (bool, map[string]interface{}, error) {
	weather, err := w.GetWeatherByCity(city)
	if err != nil {
		return false, nil, err
	}
	temp := weather.Main.Temp

	var triggered bool
	switch condition {
	case "above":
		triggered = temp > threshold
	case "below":
		triggered = temp < threshold
	case "equal":
		triggered = temp == threshold
	default:
		return false, nil, fmt.Errorf("unknown condition: %s", condition)
	}

	data := map[string]interface{}{
		"temperature": temp,
		"feels_like":  weather.Main.FeelsLike,
		"city":        weather.Name,
		"country":     weather.Sys.Country,
		"weather":     weather.Weather[0].Main,
		"description": weather.Weather[0].Description,
		"humidity":    weather.Main.Humidity,
		"wind_speed":  weather.Wind.Speed,
	}
	return triggered, data, nil
}

// CheckWeatherCondition vérifie si une condition météo spécifique est présente
func (w *WeatherConnector) CheckWeatherCondition(city string, condition string) (bool, map[string]interface{}, error) {
	weather, err := w.GetWeatherByCity(city)
	if err != nil {
		return false, nil, err
	}

	currentWeather := strings.ToLower(weather.Weather[0].Main)
	condition = strings.ToLower(condition)

	triggered := false
	switch condition {
	case "rain", "rainy", "pluie":
		triggered = currentWeather == "rain" || currentWeather == "drizzle"
	case "snow", "neige":
		triggered = currentWeather == "snow"
	case "clear", "sunny", "ensoleillé":
		triggered = currentWeather == "clear"
	case "clouds", "cloudy", "nuageux":
		triggered = currentWeather == "clouds"
	case "storm", "thunderstorm", "orage":
		triggered = currentWeather == "thunderstorm"
	case "fog", "mist", "brouillard":
		triggered = currentWeather == "fog" || currentWeather == "mist"
	default:
		triggered = currentWeather == condition
	}

	data := map[string]interface{}{
		"temperature": weather.Main.Temp,
		"feels_like":  weather.Main.FeelsLike,
		"city":        weather.Name,
		"country":     weather.Sys.Country,
		"weather":     weather.Weather[0].Main,
		"description": weather.Weather[0].Description,
		"humidity":    weather.Main.Humidity,
		"wind_speed":  weather.Wind.Speed,
	}
	return triggered, data, nil
}

// CheckHumidityThreshold vérifie si l'humidité dépasse un seuil
func (w *WeatherConnector) CheckHumidityThreshold(city string, threshold int, condition string) (bool, map[string]interface{}, error) {
	weather, err := w.GetWeatherByCity(city)
	if err != nil {
		return false, nil, err
	}
	humidity := weather.Main.Humidity

	var triggered bool
	switch condition {
	case "above":
		triggered = humidity > threshold
	case "below":
		triggered = humidity < threshold
	default:
		return false, nil, fmt.Errorf("unknown condition: %s", condition)
	}

	data := map[string]interface{}{
		"temperature": weather.Main.Temp,
		"humidity":    humidity,
		"city":        weather.Name,
		"country":     weather.Sys.Country,
		"weather":     weather.Weather[0].Main,
		"description": weather.Weather[0].Description,
	}
	return triggered, data, nil
}

// SendWeatherAlert envoie une alerte météo (pour les réactions)
func (w *WeatherConnector) SendWeatherAlert(city string, message string) (map[string]interface{}, error) {
	weather, err := w.GetWeatherByCity(city)
	if err != nil {
		return nil, err
	}
	alert := map[string]interface{}{
		"message":     message,
		"city":        weather.Name,
		"temperature": weather.Main.Temp,
		"weather":     weather.Weather[0].Main,
		"description": weather.Weather[0].Description,
	}
	fmt.Printf("Weather Alert for %s: %s (Temp: %.1f°C, Weather: %s)\n",
		weather.Name, message, weather.Main.Temp, weather.Weather[0].Description)
	return alert, nil
}

// ExecuteWeatherAction exécute une action météo
func ExecuteWeatherAction(actionName string, params map[string]interface{}, apiKey string) (bool, map[string]interface{}, error) {
	connector := NewWeatherConnector(apiKey)
	city, ok := params["city"].(string)
	if !ok || city == "" {
		return false, nil, fmt.Errorf("city parameter is required")
	}

	switch actionName {
	case "temperature_threshold":
		thresholdFloat, ok := params["threshold"].(float64)
		if !ok {
			if thresholdStr, ok := params["threshold"].(string); ok {
				var err error
				thresholdFloat, err = strconv.ParseFloat(thresholdStr, 64)
				if err != nil {
					return false, nil, fmt.Errorf("invalid threshold value")
				}
			} else if thresholdInt, ok := params["threshold"].(int); ok {
				thresholdFloat = float64(thresholdInt)
			} else {
				return false, nil, fmt.Errorf("threshold parameter is required")
			}
		}
		condition, ok := params["condition"].(string)
		if !ok {
			condition = "above"
		}
		return connector.CheckTemperatureThreshold(city, thresholdFloat, condition)

	case "weather_condition":
		condition, ok := params["condition"].(string)
		if !ok || condition == "" {
			return false, nil, fmt.Errorf("condition parameter is required")
		}
		return connector.CheckWeatherCondition(city, condition)

	case "humidity_threshold":
		thresholdInt, ok := params["threshold"].(int)
		if !ok {
			if thresholdFloat, ok := params["threshold"].(float64); ok {
				thresholdInt = int(thresholdFloat)
			} else if thresholdStr, ok := params["threshold"].(string); ok {
				var err error
				thresholdInt, err = strconv.Atoi(thresholdStr)
				if err != nil {
					return false, nil, fmt.Errorf("invalid threshold value")
				}
			} else {
				return false, nil, fmt.Errorf("threshold parameter is required")
			}
		}
		condition, ok := params["condition"].(string)
		if !ok {
			condition = "above"
		}
		return connector.CheckHumidityThreshold(city, thresholdInt, condition)

	default:
		return false, nil, fmt.Errorf("unknown Weather action: %s", actionName)
	}
}

// ExecuteWeatherReaction exécute une réaction météo
func ExecuteWeatherReaction(reactionName string, params map[string]interface{}, apiKey string) (map[string]interface{}, error) {
	connector := NewWeatherConnector(apiKey)
	city, ok := params["city"].(string)
	if !ok || city == "" {
		return nil, fmt.Errorf("city parameter is required")
	}

	switch reactionName {
	case "send_weather_alert":
		message, ok := params["message"].(string)
		if !ok {
			message = "Weather alert triggered"
		}
		return connector.SendWeatherAlert(city, message)

	case "get_weather_info":
		weather, err := connector.GetWeatherByCity(city)
		if err != nil {
			return nil, err
		}
		info := map[string]interface{}{
			"city":        weather.Name,
			"country":     weather.Sys.Country,
			"temperature": weather.Main.Temp,
			"feels_like":  weather.Main.FeelsLike,
			"weather":     weather.Weather[0].Main,
			"description": weather.Weather[0].Description,
			"humidity":    weather.Main.Humidity,
			"wind_speed":  weather.Wind.Speed,
		}
		fmt.Printf("Weather Info for %s: %.1f°C, %s\n",
			weather.Name, weather.Main.Temp, weather.Weather[0].Description)
		return info, nil

	default:
		return nil, fmt.Errorf("unknown Weather reaction: %s", reactionName)
	}
}
