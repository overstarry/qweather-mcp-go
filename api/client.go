package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// API response status codes
const (
	APICodeSuccess      = "200"
	APICodeUnauthorized = "401"
	APICodeNotFound     = "404"
	APICodeUnknown      = "unknown"
)

// Logging constants
const (
	MaxLogBodyLength = 1000 // Maximum length of response body to log
)

// Client QWeather API client
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
	LogLevel   LogLevel
}

// NewClient Create a new API client
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,              // Maximum idle connections across all hosts
				MaxIdleConnsPerHost: 10,               // Maximum idle connections per host
				IdleConnTimeout:     90 * time.Second, // How long idle connections stay alive
				DisableCompression:  false,            // Enable compression
				ForceAttemptHTTP2:   true,             // Enable HTTP/2
			},
		},
		LogLevel: LogLevelError, // Default to error logging only
	}
}

// SetLogLevel sets the logging level
func (c *Client) SetLogLevel(level LogLevel) {
	c.LogLevel = level
}

// MakeRequest Send API request
func (c *Client) MakeRequest(endpoint string, params map[string]string, pathParams ...string) ([]byte, error) {
	return c.MakeRequestWithContext(context.Background(), endpoint, params, pathParams...)
}

// MakeRequestWithContext Send API request with context support for timeout control
func (c *Client) MakeRequestWithContext(ctx context.Context, endpoint string, params map[string]string, pathParams ...string) ([]byte, error) {
	var urlStr string

	// Handle path parameters
	if len(pathParams) > 0 {
		// Replace placeholders in the path
		endpointWithParams := endpoint
		for _, param := range pathParams {
			endpointWithParams = strings.Replace(endpointWithParams, "{}", param, 1)
		}
		urlStr = fmt.Sprintf("%s%s", c.BaseURL, endpointWithParams)
	} else {
		urlStr = fmt.Sprintf("%s%s", c.BaseURL, endpoint)
	}

	// Create URL and add query parameters
	u, err := url.Parse(urlStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	q := u.Query()
	for key, value := range params {
		q.Add(key, value)
	}
	u.RawQuery = q.Encode()

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add API key to request header
	req.Header.Add("X-QW-Api-Key", c.APIKey)

	// Send request
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		// Sanitize URL by removing query parameters to prevent leaking sensitive info
		sanitizedURL := fmt.Sprintf("%s://%s%s", u.Scheme, u.Host, u.Path)
		return nil, fmt.Errorf("API request failed, status code: %d, endpoint: %s", resp.StatusCode, sanitizedURL)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Output response information based on log level
	if c.LogLevel >= LogLevelDebug {
		// Output full response at debug level
		bodyPreview := string(body)
		if len(bodyPreview) > MaxLogBodyLength {
			bodyPreview = bodyPreview[:MaxLogBodyLength] + "... (truncated)"
		}
		fmt.Fprintf(os.Stderr, "API Response [%s]: Status=%d, Body=%s\n", endpoint, resp.StatusCode, bodyPreview)
	} else if c.LogLevel >= LogLevelInfo {
		// Output only status code and endpoint at info level
		fmt.Fprintf(os.Stderr, "API Response [%s]: Status=%d\n", endpoint, resp.StatusCode)
	}

	return body, nil
}

// GetLocationByName Get location information by city name
func (c *Client) GetLocationByName(cityName string) (*LocationResponse, error) {
	params := map[string]string{
		"location": cityName,
	}

	data, err := c.MakeRequest("/geo/v2/city/lookup", params)
	if err != nil {
		return nil, err
	}

	var response LocationResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("failed to parse location data: %w", err)
	}

	if response.Code != APICodeSuccess {
		return nil, fmt.Errorf("API returned error code: %s", response.Code)
	}

	return &response, nil
}

// GetCityCoordinates Helper function to get city coordinates and info by name
// This eliminates duplicate city lookup code across tools
func (c *Client) GetCityCoordinates(cityName string) (lat, lon string, cityInfo *Location, err error) {
	locationData, err := c.GetLocationByName(cityName)
	if err != nil {
		return "", "", nil, fmt.Errorf("failed to query city: %w", err)
	}

	if locationData.Code != APICodeSuccess {
		return "", "", nil, fmt.Errorf("failed to query city, API returned error code: %s", locationData.Code)
	}

	if len(locationData.Location) == 0 {
		return "", "", nil, fmt.Errorf("no matching city found")
	}

	info := &locationData.Location[0]
	latF, latErr := strconv.ParseFloat(info.Lat, 64)
	lonF, lonErr := strconv.ParseFloat(info.Lon, 64)
	if latErr != nil || lonErr != nil || math.IsNaN(latF) || math.IsNaN(lonF) || math.Abs(latF) > 90 || math.Abs(lonF) > 180 {
		return "", "", nil, fmt.Errorf("invalid city coordinates")
	}
	lat = fmt.Sprintf("%.2f", latF)
	lon = fmt.Sprintf("%.2f", lonF)

	return lat, lon, info, nil
}

func (c *Client) requestWeather(path, lat, lon string, params map[string]string, result any) error {
	if params == nil {
		params = make(map[string]string)
	}
	params["localTime"] = "true"
	data, err := c.MakeRequest(path+"/"+lat+"/"+lon, params)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

func (c *Client) GetWeatherNow(lat, lon string) (*WeatherNowResponse, error) {
	var result WeatherNowResponse
	if err := c.requestWeather("/weather/v1/current", lat, lon, nil, &result); err != nil {
		return nil, err
	}
	if result.ValidTime == "" || result.Temperature.Value == nil {
		return nil, fmt.Errorf("incomplete current weather response")
	}
	return &result, nil
}

func (c *Client) GetWeatherForecast(lat, lon, days string) (*WeatherDailyResponse, error) {
	if days != "3d" && days != "7d" && days != "10d" {
		return nil, fmt.Errorf("invalid forecast days: %s", days)
	}
	var result WeatherDailyResponse
	if err := c.requestWeather("/weather/v1/daily", lat, lon, map[string]string{"days": strings.TrimSuffix(days, "d")}, &result); err != nil {
		return nil, err
	}
	if len(result.Days) == 0 {
		return nil, fmt.Errorf("empty daily forecast")
	}
	for _, day := range result.Days {
		if day.ForecastStartTime == "" || day.TemperatureMin.Value == nil || day.TemperatureMax.Value == nil {
			return nil, fmt.Errorf("incomplete daily forecast")
		}
	}
	return &result, nil
}

func (c *Client) GetHourlyForecast(lat, lon, hours string) (*HourlyResponse, error) {
	if hours != "24h" && hours != "72h" && hours != "168h" {
		return nil, fmt.Errorf("invalid forecast hours: %s", hours)
	}
	var result HourlyResponse
	if err := c.requestWeather("/weather/v1/hourly", lat, lon, map[string]string{"hours": strings.TrimSuffix(hours, "h")}, &result); err != nil {
		return nil, err
	}
	if len(result.Hours) == 0 {
		return nil, fmt.Errorf("empty hourly forecast")
	}
	for _, hour := range result.Hours {
		if hour.ForecastTime == "" || hour.Temperature.Value == nil {
			return nil, fmt.Errorf("incomplete hourly forecast")
		}
	}
	return &result, nil
}

func (c *Client) GetWeatherWarning(lat, lon string) (*WarningResponse, error) {
	var result WarningResponse
	if err := c.requestWeather("/weatheralert/v1/current", lat, lon, nil, &result); err != nil {
		return nil, err
	}
	if result.Alerts == nil && !result.Metadata.ZeroResult {
		return nil, fmt.Errorf("missing weather alerts")
	}
	for _, alert := range result.Alerts {
		if alert.Headline == "" && alert.Description == "" && alert.EventType.Name == "" {
			return nil, fmt.Errorf("incomplete weather alert")
		}
	}
	return &result, nil
}

// GetMinutelyPrecipitation Get minutely precipitation forecast
func (c *Client) GetMinutelyPrecipitation(location string) (*MinutelyResponse, error) {
	params := map[string]string{
		"location": location,
	}

	data, err := c.MakeRequest("/v7/minutely/5m", params)
	if err != nil {
		return nil, err
	}

	var response MinutelyResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("failed to parse minutely precipitation data: %w", err)
	}

	return &response, nil
}

// GetWeatherIndices Get weather life indices
func (c *Client) GetWeatherIndices(locationID, days, indexType string) (*IndicesResponse, error) {
	params := map[string]string{
		"location": locationID,
		"type":     indexType,
	}

	data, err := c.MakeRequest(fmt.Sprintf("/v7/indices/%s", days), params)
	if err != nil {
		return nil, err
	}

	var response IndicesResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("failed to parse life indices data: %w", err)
	}

	return &response, nil
}

// GetAirQuality Get real-time air quality
func (c *Client) GetAirQuality(lat, lon string) (*AirQualityResponse, error) {
	endpoint := fmt.Sprintf("/airquality/v1/current/%s/%s", lat, lon)

	data, err := c.MakeRequest(endpoint, map[string]string{}, lat, lon)
	if err != nil {
		return nil, err
	}

	var response AirQualityResponse
	if err := json.Unmarshal(data, &response); err != nil {
		if c.LogLevel >= LogLevelError {
			rawData := string(data)
			fmt.Fprintf(os.Stderr, "Error parsing air quality data: %v, raw data: %s\n", err, rawData[:min(len(rawData), maxErrorLogLength)])
		}
		return nil, fmt.Errorf("failed to parse air quality data: %w", err)
	}

	// Check if Code field is empty and handle it consistently
	if response.Code == "" {
		if c.LogLevel >= LogLevelInfo {
			fmt.Fprintf(os.Stderr, "WARNING: Empty Code field in AirQualityResponse\n")
		}
		// Empty code is treated as unknown/invalid response
		if len(response.Indexes) == 0 {
			return nil, fmt.Errorf("API returned invalid response: empty code and no data")
		}
		// If we have data, set a default code
		response.Code = APICodeUnknown
	}

	return &response, nil
}

// GetAirQualityHourly Get hourly air quality forecast
func (c *Client) GetAirQualityHourly(lat, lon string) (*AirQualityHourlyResponse, error) {
	endpoint := fmt.Sprintf("/airquality/v1/hourly/%s/%s", lat, lon)

	data, err := c.MakeRequest(endpoint, map[string]string{}, lat, lon)
	if err != nil {
		return nil, err
	}

	var response AirQualityHourlyResponse
	if err := json.Unmarshal(data, &response); err != nil {
		if c.LogLevel >= LogLevelError {
			rawData := string(data)
			fmt.Fprintf(os.Stderr, "Error parsing hourly air quality data: %v, raw data: %s\n", err, rawData[:min(len(rawData), maxErrorLogLength)])
		}
		return nil, fmt.Errorf("failed to parse hourly air quality data: %w", err)
	}

	// Check if Code field is empty and handle it consistently
	if response.Code == "" {
		if c.LogLevel >= LogLevelInfo {
			fmt.Fprintf(os.Stderr, "WARNING: Empty Code field in AirQualityHourlyResponse\n")
		}
		// Empty code is treated as unknown/invalid response
		if len(response.Hours) == 0 {
			return nil, fmt.Errorf("API returned invalid response: empty code and no data")
		}
		// If we have data, set a default code
		response.Code = APICodeUnknown
	}

	return &response, nil
}

// Logging truncation limit
const maxErrorLogLength = 500

// GetAirQualityDaily Get daily air quality forecast
func (c *Client) GetAirQualityDaily(lat, lon string) (*AirQualityDailyResponse, error) {
	endpoint := fmt.Sprintf("/airquality/v1/daily/%s/%s", lat, lon)

	data, err := c.MakeRequest(endpoint, map[string]string{}, lat, lon)
	if err != nil {
		return nil, err
	}

	var response AirQualityDailyResponse
	if err := json.Unmarshal(data, &response); err != nil {
		if c.LogLevel >= LogLevelError {
			rawData := string(data)
			fmt.Fprintf(os.Stderr, "Error parsing daily air quality data: %v, raw data: %s\n", err, rawData[:min(len(rawData), maxErrorLogLength)])
		}
		return nil, fmt.Errorf("failed to parse daily air quality data: %w", err)
	}

	// Check if Code field is empty and handle it consistently
	if response.Code == "" {
		if c.LogLevel >= LogLevelInfo {
			fmt.Fprintf(os.Stderr, "WARNING: Empty Code field in AirQualityDailyResponse\n")
		}
		// Empty code is treated as unknown/invalid response
		if len(response.Days) == 0 {
			return nil, fmt.Errorf("API returned invalid response: empty code and no data")
		}
		// If we have data, set a default code
		response.Code = APICodeUnknown
	}

	return &response, nil
}
