package tools

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/overstarry/qweather-mcp-go/api"
)

func weatherClient(t *testing.T, endpoint, query, body string) *api.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/geo/v2/city/lookup" {
			if r.URL.Query().Get("location") != "Beijing" {
				t.Errorf("unexpected lookup: %s", r.URL)
			}
			w.Write([]byte(`{"code":"200","location":[{"name":"Beijing","lat":"39.9042","lon":"116.4074"}]}`))
			return
		}
		if r.URL.Path != endpoint+"/39.90/116.41" || r.URL.RawQuery != query {
			t.Errorf("unexpected request: %s", r.URL)
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return api.NewClient(server.URL, "test-key")
}

func checkReport(t *testing.T, report string, err error, expected ...string) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range expected {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in %q", want, report)
		}
	}
}

func TestHandleWeatherNow_Success(t *testing.T) {
	client := weatherClient(t, "/weather/v1/current", "localTime=true", `{
 "metadata":{"attributions":["Source A"]},"validTime":"2026-10-10T10:00+08:00",
 "condition":{"text":"Clear"},"temperature":{"value":0,"unit":"°C"},
 "humidity":0.69,"visibility":{"value":12500,"unit":"m"},
 "precipitation":{"amount":{"value":0,"unit":"mm"}}}`)
	out, err := handleWeatherNow(client, WeatherNowInput{CityName: "Beijing"})
	checkReport(t, out.WeatherInfo, err, "Current Weather - Beijing", "0°C", "69%", "12500m", "0mm", "Clear", "Source A", "2026-10-10T10:00+08:00")
}

func TestHandleWeatherForecast(t *testing.T) {
	for _, tc := range []struct{ days, count string }{{"", "3"}, {"3d", "3"}, {"7d", "7"}, {"10d", "10"}} {
		t.Run("days="+tc.days, func(t *testing.T) {
			client := weatherClient(t, "/weather/v1/daily", "days="+tc.count+"&localTime=true", `{"days":[{
 "forecastStartTime":"2026-10-10T00:00+08:00",
 "temperatureMin":{"value":-1,"unit":"°C"},"temperatureMax":{"value":12,"unit":"°C"},
 "daytime":{"condition":{"text":"Sunny"},"humidity":0.4},
 "nighttime":{"condition":{"text":"Rain"},"precipitation":{"amount":{"value":2,"unit":"mm"}}},
 "uvIndexMax":0}]}`)
			out, err := handleWeatherForecast(client, WeatherForecastInput{CityName: "Beijing", Days: tc.days})
			checkReport(t, out.ForecastInfo, err, tc.count+" Day Weather Forecast - Beijing", "Date: 2026-10-10", "-1°C ~ 12°C", "Day: Sunny", "Night: Rain", "40%", "2mm", "Max UV Index: 0")
		})
	}
}

func TestHandleWeatherForecast_InvalidDays(t *testing.T) {
	for _, days := range []string{"15d", "30d", "5d"} {
		_, err := handleWeatherForecast(nil, WeatherForecastInput{CityName: "Beijing", Days: days})
		if err == nil || !strings.Contains(err.Error(), "invalid days parameter") {
			t.Errorf("days=%q: %v", days, err)
		}
	}
}

func TestHandleMinutelyPrecipitation_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/geo/v2/city/lookup":
			json.NewEncoder(w).Encode(api.LocationResponse{
				Code: "200",
				Location: []api.Location{{
					Name: "Beijing", ID: "101010100", Lat: "39.90", Lon: "116.41", Adm1: "Beijing", Adm2: "Beijing",
				}},
			})
		case "/v7/minutely/5m":
			resp := api.MinutelyResponse{
				Code:       "200",
				UpdateTime: "2024-01-01T12:00+08:00",
				FxLink:     "https://example.com",
				Summary:    "No precipitation in the next 2 hours",
			}
			resp.Minutely = append(resp.Minutely, struct {
				FxTime string `json:"fxTime"`
				Precip string `json:"precip"`
				Type   string `json:"type"`
			}{
				FxTime: "2024-01-01T12:05+08:00",
				Precip: "0.2",
				Type:   "rain",
			})
			json.NewEncoder(w).Encode(resp)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := api.NewClient(server.URL, "test-key")
	out, err := handleMinutelyPrecipitation(client, MinutelyPrecipitationInput{CityName: "Beijing"})
	if err != nil {
		t.Fatalf("handleMinutelyPrecipitation failed: %v", err)
	}
	if !strings.Contains(out.PrecipitationInfo, "2-Hour Precipitation Forecast:") {
		t.Fatalf("PrecipitationInfo = %q, want to contain %q", out.PrecipitationInfo, "2-Hour Precipitation Forecast:")
	}
	if !strings.Contains(out.PrecipitationInfo, "Data Source: https://example.com") {
		t.Fatalf("PrecipitationInfo = %q, want to contain %q", out.PrecipitationInfo, "Data Source: https://example.com")
	}
}

func TestHandleHourlyForecast(t *testing.T) {
	for _, tc := range []struct{ hours, count string }{{"", "24"}, {"24h", "24"}, {"72h", "72"}, {"168h", "168"}} {
		t.Run("hours="+tc.hours, func(t *testing.T) {
			client := weatherClient(t, "/weather/v1/hourly", "hours="+tc.count+"&localTime=true", `{"hours":[{
 "forecastTime":"2026-10-10T11:00+08:00","temperature":{"value":10.5,"unit":"°C"},
 "wind":{"speed":{"value":4.3,"unit":"m/s"},"scale":3,"direction":{"compass":"nw"}},
 "cloudCover":0,"humidity":0.93,"dewPoint":{"value":8,"unit":"°C"}}]}`)
			out, err := handleHourlyForecast(client, HourlyForecastInput{CityName: "Beijing", Hours: tc.hours})
			checkReport(t, out.HourlyInfo, err, tc.count+" Hour Weather Forecast - Beijing", "2026-10-10T11:00+08:00", "10.5°C", "nw (Force 3, 4.3m/s)", "93%", "Cloud Cover: 0%", "Dew Point: 8°C")
		})
	}
}

func TestHandleHourlyForecast_InvalidHours(t *testing.T) {
	client := api.NewClient("http://example.com", "test-key")
	_, err := handleHourlyForecast(client, HourlyForecastInput{CityName: "Beijing", Hours: "48h"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestHandleWeatherWarning_NoWarnings(t *testing.T) {
	for _, body := range []string{`{"metadata":{"zeroResult":true}}`, `{"alerts":[]}`} {
		client := weatherClient(t, "/weatheralert/v1/current", "localTime=true", body)
		out, err := handleWeatherWarning(client, WeatherWarningInput{CityName: "Beijing"})
		checkReport(t, out.WarningInfo, err, "has no active weather warnings")
	}
}

func TestHandleWeatherWarning_WithWarning(t *testing.T) {
	client := weatherClient(t, "/weatheralert/v1/current", "localTime=true", `{
 "metadata":{"attributions":["Agency notice"]},"alerts":[{
 "headline":"Heavy rain","senderName":"Local agency","issuedTime":"2026-10-10T10:00+08:00",
 "messageType":{"code":"update"},"eventType":{"name":"Rain"},"color":{"code":"blue"},
 "severity":"minor","effectiveTime":"2026-10-10T11:00+08:00","expireTime":null,
 "description":"Rain expected","instruction":"Stay inside"}]}`)
	out, err := handleWeatherWarning(client, WeatherWarningInput{CityName: "Beijing"})
	checkReport(t, out.WarningInfo, err, "Heavy rain", "Local agency", "minor (blue)", "11:00+08:00 to Not specified", "update", "Rain expected", "Stay inside", "Agency notice")
}

func TestHandleWeatherIndices_Defaults(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/geo/v2/city/lookup":
			json.NewEncoder(w).Encode(api.LocationResponse{
				Code: "200",
				Location: []api.Location{{
					Name: "Beijing", ID: "101010100", Lat: "39.90", Lon: "116.41", Adm1: "Beijing", Adm2: "Beijing",
				}},
			})
		case "/v7/indices/1d":
			resp := api.IndicesResponse{Code: "200", UpdateTime: "2024-01-01T12:00+08:00"}
			resp.Daily = append(resp.Daily, struct {
				Date     string `json:"date"`
				Type     string `json:"type"`
				Name     string `json:"name"`
				Level    string `json:"level"`
				Category string `json:"category"`
				Text     string `json:"text"`
			}{
				Date: "2024-01-01", Type: "5", Name: "UV Index", Level: "2", Category: "Low", Text: "No special protection needed.",
			})
			json.NewEncoder(w).Encode(resp)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := api.NewClient(server.URL, "test-key")
	out, err := handleWeatherIndices(client, WeatherIndicesInput{CityName: "Beijing"})
	if err != nil {
		t.Fatalf("handleWeatherIndices failed: %v", err)
	}
	if !strings.Contains(out.IndicesInfo, "1-day Weather Indices - Beijing") {
		t.Fatalf("IndicesInfo = %q, want to contain %q", out.IndicesInfo, "1-day Weather Indices - Beijing")
	}
}

func TestHandleAirQuality_UnknownCodeWithData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/geo/v2/city/lookup":
			json.NewEncoder(w).Encode(api.LocationResponse{
				Code: "200",
				Location: []api.Location{{
					Name: "Beijing", ID: "101010100", Lat: "39.90", Lon: "116.41", Adm1: "Beijing", Adm2: "Beijing",
				}},
			})
		case "/airquality/v1/current/39.90/116.41":
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"indexes":[{"code":"qaqi","name":"QAQI","aqi":50,"aqiDisplay":"50"}],"pollutants":[]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := api.NewClient(server.URL, "test-key")
	out, err := handleAirQuality(client, AirQualityInput{CityName: "Beijing"})
	if err != nil {
		t.Fatalf("handleAirQuality failed: %v", err)
	}
	if !strings.Contains(out.AirQualityInfo, "Real-time Air Quality - Beijing") {
		t.Fatalf("AirQualityInfo = %q, want to contain %q", out.AirQualityInfo, "Real-time Air Quality - Beijing")
	}
}

func TestHandleAirQualityHourly_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/geo/v2/city/lookup":
			json.NewEncoder(w).Encode(api.LocationResponse{
				Code: "200",
				Location: []api.Location{{
					Name: "Beijing", ID: "101010100", Lat: "39.90", Lon: "116.41", Adm1: "Beijing", Adm2: "Beijing",
				}},
			})
		case "/airquality/v1/hourly/39.90/116.41":
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"code":"200","hours":[{"forecastTime":"2024-01-01T00:00:00Z","indexes":[{"code":"qaqi","name":"QAQI","aqi":50,"aqiDisplay":"50","level":"1","category":"Good"}],"pollutants":[]} ]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := api.NewClient(server.URL, "test-key")
	out, err := handleAirQualityHourly(client, AirQualityHourlyInput{CityName: "Beijing"})
	if err != nil {
		t.Fatalf("handleAirQualityHourly failed: %v", err)
	}
	if !strings.Contains(out.HourlyInfo, "24-hour Air Quality Forecast - Beijing") {
		t.Fatalf("HourlyInfo = %q, want to contain %q", out.HourlyInfo, "24-hour Air Quality Forecast - Beijing")
	}
}

func TestHandleAirQualityDaily_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/geo/v2/city/lookup":
			json.NewEncoder(w).Encode(api.LocationResponse{
				Code: "200",
				Location: []api.Location{{
					Name: "Beijing", ID: "101010100", Lat: "39.90", Lon: "116.41", Adm1: "Beijing", Adm2: "Beijing",
				}},
			})
		case "/airquality/v1/daily/39.90/116.41":
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"code":"200","days":[{"forecastStartTime":"2024-01-01T00:00:00Z","forecastEndTime":"2024-01-02T00:00:00Z","indexes":[{"code":"qaqi","name":"QAQI","aqi":50,"aqiDisplay":"50","level":"1","category":"Good"}],"pollutants":[]} ]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := api.NewClient(server.URL, "test-key")
	out, err := handleAirQualityDaily(client, AirQualityDailyInput{CityName: "Beijing"})
	if err != nil {
		t.Fatalf("handleAirQualityDaily failed: %v", err)
	}
	if !strings.Contains(out.DailyInfo, "3-day Air Quality Forecast - Beijing") {
		t.Fatalf("DailyInfo = %q, want to contain %q", out.DailyInfo, "3-day Air Quality Forecast - Beijing")
	}
}
