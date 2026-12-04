package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestNewClient tests client creation
func TestNewClient(t *testing.T) {
	client := NewClient("https://api.example.com", "test-key")

	if client.BaseURL != "https://api.example.com" {
		t.Errorf("Expected BaseURL to be 'https://api.example.com', got '%s'", client.BaseURL)
	}

	if client.APIKey != "test-key" {
		t.Errorf("Expected APIKey to be 'test-key', got '%s'", client.APIKey)
	}

	if client.LogLevel != LogLevelError {
		t.Errorf("Expected default LogLevel to be LogLevelError, got %v", client.LogLevel)
	}

	if client.HTTPClient == nil {
		t.Error("Expected HTTPClient to be initialized")
	}
}

// TestSetLogLevel tests log level setting
func TestSetLogLevel(t *testing.T) {
	client := NewClient("https://api.example.com", "test-key")

	client.SetLogLevel(LogLevelDebug)
	if client.LogLevel != LogLevelDebug {
		t.Errorf("Expected LogLevel to be LogLevelDebug, got %v", client.LogLevel)
	}
}

// TestMakeRequest tests basic API request
func TestMakeRequest(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check API key header
		if r.Header.Get("X-QW-Api-Key") != "test-key" {
			t.Error("API key header not set correctly")
		}

		// Check query parameters
		if r.URL.Query().Get("location") != "beijing" {
			t.Error("Query parameter not set correctly")
		}

		// Return mock response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":"200","data":"test"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	params := map[string]string{
		"location": "beijing",
	}

	body, err := client.MakeRequest("/test", params)
	if err != nil {
		t.Fatalf("MakeRequest failed: %v", err)
	}

	var response map[string]string
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response["code"] != "200" {
		t.Errorf("Expected code '200', got '%s'", response["code"])
	}
}

// TestMakeRequestWithContext tests request with context
func TestMakeRequestWithContext(t *testing.T) {
	// Create slow server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":"200"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	// Create context with short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := client.MakeRequestWithContext(ctx, "/test", map[string]string{})
	if err == nil {
		t.Error("Expected timeout error, got nil")
	}
}

// TestMakeRequestHTTPError tests HTTP error handling
func TestMakeRequestHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	_, err := client.MakeRequest("/test", map[string]string{})
	if err == nil {
		t.Error("Expected error for non-200 status code")
	}
}

// TestGetLocationByName tests city location lookup
func TestGetLocationByName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := LocationResponse{
			Code: APICodeSuccess,
			Location: []Location{
				{
					Name:    "Beijing",
					ID:      "101010100",
					Lat:     "39.90",
					Lon:     "116.41",
					Adm1:    "Beijing",
					Adm2:    "Beijing",
					Country: "China",
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	locationData, err := client.GetLocationByName("Beijing")
	if err != nil {
		t.Fatalf("GetLocationByName failed: %v", err)
	}

	if locationData.Code != APICodeSuccess {
		t.Errorf("Expected code '%s', got '%s'", APICodeSuccess, locationData.Code)
	}

	if len(locationData.Location) == 0 {
		t.Error("Expected at least one location")
	}

	if locationData.Location[0].Name != "Beijing" {
		t.Errorf("Expected city name 'Beijing', got '%s'", locationData.Location[0].Name)
	}
}

// TestGetCityCoordinates tests city coordinates helper function
func TestGetCityCoordinates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := LocationResponse{
			Code: APICodeSuccess,
			Location: []Location{
				{
					Name: "Shanghai",
					ID:   "101020100",
					Lat:  "31.2304",
					Lon:  "121.4737",
					Adm1: "Shanghai",
					Adm2: "Shanghai",
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	lat, lon, cityInfo, err := client.GetCityCoordinates("Shanghai")
	if err != nil {
		t.Fatalf("GetCityCoordinates failed: %v", err)
	}

	if lat != "31.23" {
		t.Errorf("Expected lat '31.23', got '%s'", lat)
	}

	if lon != "121.47" {
		t.Errorf("Expected lon '121.47', got '%s'", lon)
	}

	if cityInfo.Name != "Shanghai" {
		t.Errorf("Expected city name 'Shanghai', got '%s'", cityInfo.Name)
	}
}

func TestWeatherInvalidResponses(t *testing.T) {
	for _, body := range []string{`{"code":"403"}`, `{"days":[],"hours":[]}`, `{"days":[{}],"hours":[{}],"alerts":[{}]}`, `{`} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) }))
			defer server.Close()
			client := NewClient(server.URL, "test-key")
			if _, err := client.GetWeatherNow("1", "2"); err == nil {
				t.Error("accepted invalid current weather")
			}
			if _, err := client.GetWeatherForecast("1", "2", "3d"); err == nil {
				t.Error("accepted invalid daily forecast")
			}
			if _, err := client.GetHourlyForecast("1", "2", "24h"); err == nil {
				t.Error("accepted invalid hourly forecast")
			}
			if _, err := client.GetWeatherWarning("1", "2"); err == nil {
				t.Error("accepted invalid alerts")
			}
		})
	}
}

func TestGetCityCoordinates_Invalid(t *testing.T) {
	for _, lat := range []string{"", "NaN", "91", "23bad"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(LocationResponse{Code: "200", Location: []Location{{Lat: lat, Lon: "116"}}})
		}))
		_, _, _, err := NewClient(server.URL, "test-key").GetCityCoordinates("Beijing")
		server.Close()
		if err == nil {
			t.Errorf("accepted invalid latitude %q", lat)
		}
	}
}

// TestGetAirQuality tests air quality query
func TestGetAirQuality(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := AirQualityResponse{
			Code: APICodeSuccess,
			Indexes: []struct {
				Code       string `json:"code"`
				Name       string `json:"name"`
				Aqi        int    `json:"aqi"`
				AqiDisplay string `json:"aqiDisplay"`
				Level      string `json:"level,omitempty"`
				Category   string `json:"category,omitempty"`
				Color      struct {
					Red   int `json:"red"`
					Green int `json:"green"`
					Blue  int `json:"blue"`
					Alpha int `json:"alpha"`
				} `json:"color"`
				PrimaryPollutant *struct {
					Code     string `json:"code"`
					Name     string `json:"name"`
					FullName string `json:"fullName"`
				} `json:"primaryPollutant,omitempty"`
				Health *struct {
					Effect string `json:"effect"`
					Advice struct {
						GeneralPopulation   string `json:"generalPopulation"`
						SensitivePopulation string `json:"sensitivePopulation"`
					} `json:"advice"`
				} `json:"health,omitempty"`
			}{
				{
					Code:       "qaqi",
					Name:       "QAQI",
					Aqi:        50,
					AqiDisplay: "50",
					Level:      "1",
					Category:   "Good",
				},
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	airQualityData, err := client.GetAirQuality("39.90", "116.41")
	if err != nil {
		t.Fatalf("GetAirQuality failed: %v", err)
	}

	if airQualityData.Code != APICodeSuccess {
		t.Errorf("Expected code '%s', got '%s'", APICodeSuccess, airQualityData.Code)
	}

	if len(airQualityData.Indexes) == 0 {
		t.Error("Expected at least one air quality index")
	}
}

// TestGetAirQualityEmptyCode tests handling of empty Code field
func TestGetAirQualityEmptyCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Response with empty code but valid data
		response := `{"indexes":[{"code":"qaqi","name":"QAQI","aqi":50,"aqiDisplay":"50"}],"pollutants":[]}`
		w.Write([]byte(response))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	airQualityData, err := client.GetAirQuality("39.90", "116.41")
	if err != nil {
		t.Fatalf("GetAirQuality failed: %v", err)
	}

	// Should set default code to "unknown"
	if airQualityData.Code != APICodeUnknown {
		t.Errorf("Expected code to be set to '%s', got '%s'", APICodeUnknown, airQualityData.Code)
	}

	if len(airQualityData.Indexes) == 0 {
		t.Error("Expected at least one air quality index")
	}
}

// TestMinFunction tests min helper function
func TestMinFunction(t *testing.T) {
	tests := []struct {
		a        int
		b        int
		expected int
	}{
		{5, 10, 5},
		{10, 5, 5},
		{5, 5, 5},
		{0, 1, 0},
		{-1, 0, -1},
	}

	for _, tt := range tests {
		result := min(tt.a, tt.b)
		if result != tt.expected {
			t.Errorf("min(%d, %d) = %d, expected %d", tt.a, tt.b, result, tt.expected)
		}
	}
}

func TestMakeRequest_PathParamsReplacement(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/foo/a/bar/b" {
			t.Fatalf("path = %q, want %q", r.URL.Path, "/foo/a/bar/b")
		}
		if got := r.URL.Query().Get("q"); got != "a b" {
			t.Fatalf("query q = %q, want %q", got, "a b")
		}
		if r.Header.Get("X-QW-Api-Key") != "test-key" {
			t.Fatalf("X-QW-Api-Key = %q, want %q", r.Header.Get("X-QW-Api-Key"), "test-key")
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":"200"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")
	_, err := client.MakeRequest("/foo/{}/bar/{}", map[string]string{"q": "a b"}, "a", "b")
	if err != nil {
		t.Fatalf("MakeRequest failed: %v", err)
	}
}

func TestMakeRequest_HTTPError_DoesNotLeakQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")

	_, err := client.MakeRequest("/test", map[string]string{"location": "secret"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	msg := err.Error()
	if strings.Contains(msg, "location=") || strings.Contains(msg, "secret") {
		t.Fatalf("error message leaked query params: %q", msg)
	}
	if !strings.Contains(msg, "/test") {
		t.Fatalf("error message missing sanitized endpoint path: %q", msg)
	}
}

func TestGetLocationByName_CodeError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":"404","location":[]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")
	_, err := client.GetLocationByName("Nowhere")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestGetCityCoordinates_NoLocationFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":"200","location":[]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")
	_, _, _, err := client.GetCityCoordinates("Nowhere")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "no matching city found") {
		t.Fatalf("error = %q, want to contain %q", err.Error(), "no matching city found")
	}
}

func TestGetCityCoordinates_CodeErrorWrapped(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":"404","location":[]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")
	_, _, _, err := client.GetCityCoordinates("Nowhere")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to query city") {
		t.Fatalf("error = %q, want to contain %q", err.Error(), "failed to query city")
	}
}

func TestGetAirQualityEmptyCodeNoData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"indexes":[],"pollutants":[]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")
	_, err := client.GetAirQuality("39.90", "116.41")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestGetAirQualityHourlyEmptyCode_WithData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"hours":[{"forecastTime":"2024-01-01T00:00:00Z","indexes":[{"code":"qaqi","name":"QAQI","aqi":50,"aqiDisplay":"50"}],"pollutants":[]} ]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")
	got, err := client.GetAirQualityHourly("39.90", "116.41")
	if err != nil {
		t.Fatalf("GetAirQualityHourly failed: %v", err)
	}
	if got.Code != APICodeUnknown {
		t.Fatalf("Code = %q, want %q", got.Code, APICodeUnknown)
	}
	if len(got.Hours) == 0 {
		t.Fatalf("expected hours, got none")
	}
}

func TestGetAirQualityHourlyEmptyCode_NoData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"hours":[]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")
	_, err := client.GetAirQualityHourly("39.90", "116.41")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestGetAirQualityDailyEmptyCode_WithData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"days":[{"forecastStartTime":"2024-01-01T00:00:00Z","forecastEndTime":"2024-01-02T00:00:00Z","indexes":[{"code":"qaqi","name":"QAQI","aqi":50,"aqiDisplay":"50"}],"pollutants":[]} ]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")
	got, err := client.GetAirQualityDaily("39.90", "116.41")
	if err != nil {
		t.Fatalf("GetAirQualityDaily failed: %v", err)
	}
	if got.Code != APICodeUnknown {
		t.Fatalf("Code = %q, want %q", got.Code, APICodeUnknown)
	}
	if len(got.Days) == 0 {
		t.Fatalf("expected days, got none")
	}
}

func TestGetAirQualityDailyEmptyCode_NoData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"days":[]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")
	_, err := client.GetAirQualityDaily("39.90", "116.41")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
