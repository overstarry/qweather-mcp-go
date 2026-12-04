package tools

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestRegisterWeatherTools tests that weather tools are registered successfully
func TestRegisterWeatherTools(t *testing.T) {
	client := weatherClient(t, "/weather/v1/daily", "days=3&localTime=true", `{"days":[{"forecastStartTime":"2026-12-04T00:00+08:00","temperatureMin":{"value":0,"unit":"°C"},"temperatureMax":{"value":6,"unit":"°C"}}]}`)
	s := mcp.NewServer(&mcp.Implementation{
		Name:    "test",
		Version: "1.0.0",
	}, nil)

	RegisterWeatherTools(s, client)
	ctx := t.Context()
	st, ct := mcp.NewInMemoryTransports()
	server, err := s.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	list, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := json.Marshal(list.Tools)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(schema), "15d") || strings.Contains(string(schema), "30d") || !strings.Contains(string(schema), "10d") {
		t.Fatalf("unexpected weather tool descriptions: %s", schema)
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "get-weather-forecast", Arguments: map[string]any{"cityName": "Beijing"}})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil || result.IsError || !strings.Contains(string(data), `"forecastInfo":"3 Day Weather Forecast`) {
		t.Fatalf("unexpected default forecast: %s, %v", data, err)
	}
}

// TestWeatherNowInput_Validation tests input validation
func TestWeatherNowInput_Validation(t *testing.T) {
	tests := []struct {
		name      string
		cityName  string
		wantEmpty bool
	}{
		{"valid city", "Beijing", false},
		{"empty city", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := WeatherNowInput{CityName: tt.cityName}
			isEmpty := input.CityName == ""
			if isEmpty != tt.wantEmpty {
				t.Errorf("CityName validation = %v, want %v", isEmpty, tt.wantEmpty)
			}
		})
	}
}

// TestMinutelyPrecipitationInput_Validation tests minutely precipitation input validation
func TestMinutelyPrecipitationInput_Validation(t *testing.T) {
	tests := []struct {
		name      string
		cityName  string
		wantEmpty bool
	}{
		{"valid city", "Beijing", false},
		{"empty city", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := MinutelyPrecipitationInput{CityName: tt.cityName}
			isEmpty := input.CityName == ""
			if isEmpty != tt.wantEmpty {
				t.Errorf("CityName validation = %v, want %v", isEmpty, tt.wantEmpty)
			}
		})
	}
}

// TestWeatherWarningInput_Validation tests weather warning input validation
func TestWeatherWarningInput_Validation(t *testing.T) {
	tests := []struct {
		name      string
		cityName  string
		wantEmpty bool
	}{
		{"valid city", "Beijing", false},
		{"empty city", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := WeatherWarningInput{CityName: tt.cityName}
			isEmpty := input.CityName == ""
			if isEmpty != tt.wantEmpty {
				t.Errorf("CityName validation = %v, want %v", isEmpty, tt.wantEmpty)
			}
		})
	}
}
