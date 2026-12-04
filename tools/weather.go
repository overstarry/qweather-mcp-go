package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/overstarry/qweather-mcp-go/api"
)

// WeatherNowInput input parameters for get-weather-now tool
type WeatherNowInput struct {
	CityName string `json:"cityName" jsonschema:"Name of the city to query current weather for. Can be in any language (e.g. Beijing, 北京, New York, London)"`
}

// WeatherNowOutput output structure for get-weather-now tool
type WeatherNowOutput struct {
	WeatherInfo string `json:"weatherInfo" jsonschema:"Formatted current weather information"`
}

// WeatherForecastInput input parameters for get-weather-forecast tool
type WeatherForecastInput struct {
	CityName string `json:"cityName" jsonschema:"Name of the city to query weather forecast for (e.g. Beijing, New York, Tokyo)"`
	Days     string `json:"days,omitempty" jsonschema:"Number of forecast days. Valid values: 3d (3 days), 7d (7 days), or 10d (10 days). Defaults to 3d."`
}

// WeatherForecastOutput output structure for get-weather-forecast tool
type WeatherForecastOutput struct {
	ForecastInfo string `json:"forecastInfo" jsonschema:"Formatted weather forecast information"`
}

// MinutelyPrecipitationInput input parameters for get-minutely-precipitation tool
type MinutelyPrecipitationInput struct {
	CityName string `json:"cityName" jsonschema:"Name of the city to query minutely precipitation forecast for. Returns next 2 hours of precipitation data."`
}

// MinutelyPrecipitationOutput output structure for get-minutely-precipitation tool
type MinutelyPrecipitationOutput struct {
	PrecipitationInfo string `json:"precipitationInfo" jsonschema:"Formatted minutely precipitation forecast"`
}

// HourlyForecastInput input parameters for get-hourly-forecast tool
type HourlyForecastInput struct {
	CityName string `json:"cityName" jsonschema:"Name of the city to query hourly weather forecast for"`
	Hours    string `json:"hours,omitempty" jsonschema:"Number of hours to forecast. Valid values: 24h (1 day), 72h (3 days), or 168h (7 days). Defaults to 24h if not specified."`
}

// HourlyForecastOutput output structure for get-hourly-forecast tool
type HourlyForecastOutput struct {
	HourlyInfo string `json:"hourlyInfo" jsonschema:"Formatted hourly weather forecast"`
}

// WeatherWarningInput input parameters for get-weather-warning tool
type WeatherWarningInput struct {
	CityName string `json:"cityName" jsonschema:"Name of the city to query active weather warnings and alerts for"`
}

// WeatherWarningOutput output structure for get-weather-warning tool
type WeatherWarningOutput struct {
	WarningInfo string `json:"warningInfo" jsonschema:"Formatted weather warning information"`
}

func measurement(m api.Measurement) string {
	if m.Value == nil {
		return "N/A"
	}
	return fmt.Sprintf("%g%s", *m.Value, m.Unit)
}

func percent(v *float64) string {
	if v == nil {
		return "N/A"
	}
	return fmt.Sprintf("%.0f%%", *v*100)
}

func number(v *int) string {
	if v == nil {
		return "N/A"
	}
	return fmt.Sprint(*v)
}

func weatherReport(lines []string, meta api.WeatherMetadata) string {
	return strings.Join(append(lines, meta.Attributions...), "\n")
}

func handleWeatherNow(client *api.Client, input WeatherNowInput) (WeatherNowOutput, error) {
	if input.CityName == "" {
		return WeatherNowOutput{}, fmt.Errorf("city name cannot be empty")
	}
	lat, lon, cityInfo, err := client.GetCityCoordinates(input.CityName)
	if err != nil {
		return WeatherNowOutput{}, err
	}
	now, err := client.GetWeatherNow(lat, lon)
	if err != nil {
		return WeatherNowOutput{}, fmt.Errorf("failed to get real-time weather data: %w", err)
	}

	lines := []string{
		fmt.Sprintf("Current Weather - %s (%s %s):", cityInfo.Name, cityInfo.Adm1, cityInfo.Adm2),
		fmt.Sprintf("Temperature: %s (Feels like: %s)", measurement(now.Temperature), measurement(now.FeelsLike)),
		"Weather Condition: " + now.Condition.Text,
		fmt.Sprintf("Wind Direction: %s Wind Force: %s", now.Wind.Direction.Compass, number(now.Wind.Scale)),
		"Humidity: " + percent(now.Humidity),
		"Precipitation: " + measurement(now.Precipitation.Amount),
		"Pressure: " + measurement(now.Pressure),
		"Visibility: " + measurement(now.Visibility),
		"Valid Time: " + now.ValidTime,
	}
	return WeatherNowOutput{WeatherInfo: weatherReport(lines, now.Metadata)}, nil
}

func periodSummary(label string, period api.WeatherConditions) string {
	return fmt.Sprintf("%s: %s, Wind: %s (Force %s), Precipitation: %s, Humidity: %s", label, period.Condition.Text, period.Wind.Direction.Compass, number(period.Wind.Scale), measurement(period.Precipitation.Amount), percent(period.Humidity))
}

func handleWeatherForecast(client *api.Client, input WeatherForecastInput) (WeatherForecastOutput, error) {
	if input.CityName == "" {
		return WeatherForecastOutput{}, fmt.Errorf("city name cannot be empty")
	}

	if input.Days == "" {
		input.Days = "3d"
	}

	validDays := map[string]bool{"3d": true, "7d": true, "10d": true}
	if !validDays[input.Days] {
		return WeatherForecastOutput{}, fmt.Errorf("invalid days parameter: must be one of 3d, 7d, 10d")
	}

	lat, lon, cityInfo, err := client.GetCityCoordinates(input.CityName)
	if err != nil {
		return WeatherForecastOutput{}, err
	}
	weatherData, err := client.GetWeatherForecast(lat, lon, input.Days)
	if err != nil {
		return WeatherForecastOutput{}, fmt.Errorf("failed to get weather forecast data: %w", err)
	}

	lines := []string{fmt.Sprintf("%s Day Weather Forecast - %s (%s %s):", strings.TrimSuffix(input.Days, "d"), cityInfo.Name, cityInfo.Adm1, cityInfo.Adm2)}
	for _, day := range weatherData.Days {
		date, _, _ := strings.Cut(day.ForecastStartTime, "T")
		lines = append(lines, "Date: "+date,
			fmt.Sprintf("Temperature: %s ~ %s", measurement(day.TemperatureMin), measurement(day.TemperatureMax)),
			periodSummary("Day", day.Daytime), periodSummary("Night", day.Nighttime),
			fmt.Sprintf("Sunrise: %s  Sunset: %s", day.Astro.Sunrise, day.Astro.Sunset),
			"Max UV Index: "+number(day.UVIndexMax), "---")
	}
	return WeatherForecastOutput{ForecastInfo: weatherReport(lines, weatherData.Metadata)}, nil
}

func handleMinutelyPrecipitation(client *api.Client, input MinutelyPrecipitationInput) (MinutelyPrecipitationOutput, error) {
	if input.CityName == "" {
		return MinutelyPrecipitationOutput{}, fmt.Errorf("city name cannot be empty")
	}

	locationData, err := client.GetLocationByName(input.CityName)
	if err != nil {
		return MinutelyPrecipitationOutput{}, fmt.Errorf("failed to query city: %w", err)
	}

	if locationData.Code != "200" {
		return MinutelyPrecipitationOutput{}, fmt.Errorf("failed to query city, API returned an error")
	}

	if len(locationData.Location) == 0 {
		return MinutelyPrecipitationOutput{}, fmt.Errorf("no matching city found")
	}

	cityInfo := locationData.Location[0]
	location := fmt.Sprintf("%s,%s", cityInfo.Lon, cityInfo.Lat)

	precipData, err := client.GetMinutelyPrecipitation(location)
	if err != nil {
		return MinutelyPrecipitationOutput{}, fmt.Errorf("failed to get minutely precipitation forecast data: %w", err)
	}

	if precipData.Code != "200" {
		return MinutelyPrecipitationOutput{}, fmt.Errorf("failed to get minutely precipitation forecast data, API returned an error")
	}

	precipText := []string{
		fmt.Sprintf("Minutely Precipitation Forecast - %s (%s %s):", cityInfo.Name, cityInfo.Adm1, cityInfo.Adm2),
		fmt.Sprintf("Forecast Description: %s", precipData.Summary),
		fmt.Sprintf("Last Updated: %s", precipData.UpdateTime),
		"",
		"2-Hour Precipitation Forecast:",
	}

	for _, minute := range precipData.Minutely {
		timeStr := strings.Split(strings.Split(minute.FxTime, "T")[1], "+")[0]
		precipType := "Rain"
		if minute.Type == "snow" {
			precipType = "Snow"
		}
		precipText = append(precipText, fmt.Sprintf("Time: %s - %s: %smm", timeStr, precipType, minute.Precip))
	}

	precipText = append(precipText, "", fmt.Sprintf("Data Source: %s", precipData.FxLink))

	return MinutelyPrecipitationOutput{PrecipitationInfo: strings.Join(precipText, "\n")}, nil
}

func handleHourlyForecast(client *api.Client, input HourlyForecastInput) (HourlyForecastOutput, error) {
	if input.CityName == "" {
		return HourlyForecastOutput{}, fmt.Errorf("city name cannot be empty")
	}

	if input.Hours == "" {
		input.Hours = "24h"
	}

	validHours := map[string]bool{"24h": true, "72h": true, "168h": true}
	if !validHours[input.Hours] {
		return HourlyForecastOutput{}, fmt.Errorf("invalid hours parameter: must be one of 24h, 72h, 168h")
	}

	lat, lon, cityInfo, err := client.GetCityCoordinates(input.CityName)
	if err != nil {
		return HourlyForecastOutput{}, err
	}
	hourlyData, err := client.GetHourlyForecast(lat, lon, input.Hours)
	if err != nil {
		return HourlyForecastOutput{}, fmt.Errorf("failed to get hourly weather forecast data: %w", err)
	}

	lines := []string{fmt.Sprintf("%s Hour Weather Forecast - %s (%s %s):", strings.TrimSuffix(input.Hours, "h"), cityInfo.Name, cityInfo.Adm1, cityInfo.Adm2)}
	for _, hour := range hourlyData.Hours {
		lines = append(lines, "Time: "+hour.ForecastTime,
			"Temperature: "+measurement(hour.Temperature),
			"Weather: "+hour.Condition.Text,
			fmt.Sprintf("Wind Direction: %s (Force %s, %s)", hour.Wind.Direction.Compass, number(hour.Wind.Scale), measurement(hour.Wind.Speed)),
			"Humidity: "+percent(hour.Humidity),
			"Precipitation: "+measurement(hour.Precipitation.Amount),
			"Pressure: "+measurement(hour.Pressure),
			"Cloud Cover: "+percent(hour.CloudCover),
			"Dew Point: "+measurement(hour.DewPoint), "---")
	}
	return HourlyForecastOutput{HourlyInfo: weatherReport(lines, hourlyData.Metadata)}, nil
}

func handleWeatherWarning(client *api.Client, input WeatherWarningInput) (WeatherWarningOutput, error) {
	if input.CityName == "" {
		return WeatherWarningOutput{}, fmt.Errorf("city name cannot be empty")
	}

	lat, lon, cityInfo, err := client.GetCityCoordinates(input.CityName)
	if err != nil {
		return WeatherWarningOutput{}, err
	}
	warningData, err := client.GetWeatherWarning(lat, lon)
	if err != nil {
		return WeatherWarningOutput{}, fmt.Errorf("failed to get weather warning data: %w", err)
	}

	if len(warningData.Alerts) == 0 {
		warningInfo := fmt.Sprintf("Currently %s (%s %s) has no active weather warnings", cityInfo.Name, cityInfo.Adm1, cityInfo.Adm2)
		return WeatherWarningOutput{WarningInfo: weatherReport([]string{warningInfo}, warningData.Metadata)}, nil
	}

	warningText := []string{
		fmt.Sprintf("Weather Warnings - %s (%s %s):", cityInfo.Name, cityInfo.Adm1, cityInfo.Adm2),
		"",
	}

	for _, warning := range warningData.Alerts {
		startTime := warning.EffectiveTime
		if startTime == "" {
			startTime = "Not specified"
		}
		endTime := warning.ExpireTime
		if endTime == "" {
			endTime = "Not specified"
		}

		warningInfo := []string{
			fmt.Sprintf("Warning Title: %s", warning.Headline),
			fmt.Sprintf("Issuing Agency: %s", warning.SenderName),
			fmt.Sprintf("Publication Time: %s", warning.IssuedTime),
			fmt.Sprintf("Warning Type: %s", warning.EventType.Name),
			fmt.Sprintf("Severity: %s (%s)", warning.Severity, warning.Color.Code),
			fmt.Sprintf("Valid Period: %s to %s", startTime, endTime),
			fmt.Sprintf("Message Type: %s", warning.MessageType.Code),
			fmt.Sprintf("Details: %s", warning.Description),
		}
		if warning.Instruction != "" {
			warningInfo = append(warningInfo, "Instructions: "+warning.Instruction)
		}
		warningText = append(warningText, warningInfo...)
		warningText = append(warningText, "---")
	}

	return WeatherWarningOutput{WarningInfo: weatherReport(warningText, warningData.Metadata)}, nil
}

// RegisterWeatherTools Register weather-related tools
func RegisterWeatherTools(s *mcp.Server, client *api.Client) {
	// Real-time weather tool
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get-weather-now",
		Description: "Real-time weather API provides current weather conditions for cities worldwide. Available data includes: temperature, feels-like temperature, weather conditions, wind direction, wind force level, relative humidity, precipitation, atmospheric pressure, and visibility. Data is updated in real-time, providing the most accurate current weather information.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WeatherNowInput) (*mcp.CallToolResult, WeatherNowOutput, error) {
		out, err := handleWeatherNow(client, input)
		if err != nil {
			return nil, WeatherNowOutput{}, err
		}
		return nil, out, nil
	})

	// Weather forecast tool
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get-weather-forecast",
		Description: "Daily weather for 3, 7, or 10 days, including temperature range, sunrise, sunset, maximum UV index, and daytime and nighttime conditions.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WeatherForecastInput) (*mcp.CallToolResult, WeatherForecastOutput, error) {
		out, err := handleWeatherForecast(client, input)
		if err != nil {
			return nil, WeatherForecastOutput{}, err
		}
		return nil, out, nil
	})

	// Minutely precipitation forecast tool
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get-minutely-precipitation",
		Description: "Minutely precipitation forecast API provides accurate precipitation predictions for the next 2 hours for cities worldwide. Available data includes precipitation type (rain/snow) and amount for each minute. This high-precision forecast is particularly useful for outdoor activity planning and real-time weather monitoring.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input MinutelyPrecipitationInput) (*mcp.CallToolResult, MinutelyPrecipitationOutput, error) {
		out, err := handleMinutelyPrecipitation(client, input)
		if err != nil {
			return nil, MinutelyPrecipitationOutput{}, err
		}
		return nil, out, nil
	})

	// Hourly weather forecast tool
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get-hourly-forecast",
		Description: "Hourly weather for 24, 72, or 168 hours, including temperature, conditions, wind, humidity, precipitation, pressure, dew point and cloud cover.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input HourlyForecastInput) (*mcp.CallToolResult, HourlyForecastOutput, error) {
		out, err := handleHourlyForecast(client, input)
		if err != nil {
			return nil, HourlyForecastOutput{}, err
		}
		return nil, out, nil
	})

	// Weather warning tool
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get-weather-warning",
		Description: "Weather warning API provides real-time weather warning data issued by official agencies in China and multiple countries/regions worldwide. Data includes warning issuing agency, publication time, warning title, detailed warning information, warning level, warning type, and other relevant information.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input WeatherWarningInput) (*mcp.CallToolResult, WeatherWarningOutput, error) {
		out, err := handleWeatherWarning(client, input)
		if err != nil {
			return nil, WeatherWarningOutput{}, err
		}
		return nil, out, nil
	})
}
