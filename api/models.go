package api

// LocationResponse City query response
type LocationResponse struct {
	Code     string     `json:"code"`
	Location []Location `json:"location"`
}

// Location City information
type Location struct {
	Name    string `json:"name"`
	ID      string `json:"id"`
	Lat     string `json:"lat"`
	Lon     string `json:"lon"`
	Adm2    string `json:"adm2"`
	Adm1    string `json:"adm1"`
	Country string `json:"country"`
	Type    string `json:"type"`
	Rank    string `json:"rank"`
}

type WeatherMetadata struct {
	Attributions []string `json:"attributions"`
	ZeroResult   bool     `json:"zeroResult"`
}

type Measurement struct {
	Value *float64 `json:"value"`
	Unit  string   `json:"unit"`
}

type WeatherConditions struct {
	Condition struct {
		Text string `json:"text"`
	} `json:"condition"`
	Humidity *float64 `json:"humidity"`
	Wind     struct {
		Direction struct {
			Compass string `json:"compass"`
		} `json:"direction"`
		Speed Measurement `json:"speed"`
		Scale *int        `json:"scale"`
	} `json:"wind"`
	Precipitation struct {
		Amount Measurement `json:"amount"`
	} `json:"precipitation"`
}

type WeatherReading struct {
	WeatherConditions
	Temperature Measurement `json:"temperature"`
	FeelsLike   Measurement `json:"feelsLike"`
	Pressure    Measurement `json:"pressure"`
	Visibility  Measurement `json:"visibility"`
	CloudCover  *float64    `json:"cloudCover"`
	DewPoint    Measurement `json:"dewPoint"`
}

type WeatherNowResponse struct {
	Metadata  WeatherMetadata `json:"metadata"`
	ValidTime string          `json:"validTime"`
	WeatherReading
}

type WeatherDailyResponse struct {
	Metadata WeatherMetadata `json:"metadata"`
	Days     []struct {
		ForecastStartTime string      `json:"forecastStartTime"`
		TemperatureMin    Measurement `json:"temperatureMin"`
		TemperatureMax    Measurement `json:"temperatureMax"`
		UVIndexMax        *int        `json:"uvIndexMax"`
		Astro             struct {
			Sunrise string `json:"sunrise"`
			Sunset  string `json:"sunset"`
		} `json:"astro"`
		Daytime   WeatherConditions `json:"daytime"`
		Nighttime WeatherConditions `json:"nighttime"`
	} `json:"days"`
}

type HourlyResponse struct {
	Metadata WeatherMetadata `json:"metadata"`
	Hours    []struct {
		ForecastTime string `json:"forecastTime"`
		WeatherReading
	} `json:"hours"`
}

type WarningResponse struct {
	Metadata WeatherMetadata `json:"metadata"`
	Alerts   []struct {
		Headline      string `json:"headline"`
		SenderName    string `json:"senderName"`
		IssuedTime    string `json:"issuedTime"`
		EffectiveTime string `json:"effectiveTime"`
		ExpireTime    string `json:"expireTime"`
		EventType     struct {
			Name string `json:"name"`
		} `json:"eventType"`
		Severity string `json:"severity"`
		Color    struct {
			Code string `json:"code"`
		} `json:"color"`
		MessageType struct {
			Code string `json:"code"`
		} `json:"messageType"`
		Description string `json:"description"`
		Instruction string `json:"instruction"`
	} `json:"alerts"`
}

// MinutelyResponse Minutely precipitation forecast response
type MinutelyResponse struct {
	Code       string `json:"code"`
	UpdateTime string `json:"updateTime"`
	FxLink     string `json:"fxLink"`
	Summary    string `json:"summary"`
	Minutely   []struct {
		FxTime string `json:"fxTime"`
		Precip string `json:"precip"`
		Type   string `json:"type"`
	} `json:"minutely"`
}

// IndicesResponse Weather life indices response
type IndicesResponse struct {
	Code       string `json:"code"`
	UpdateTime string `json:"updateTime"`
	FxLink     string `json:"fxLink"`
	Daily      []struct {
		Date     string `json:"date"`
		Type     string `json:"type"`
		Name     string `json:"name"`
		Level    string `json:"level"`
		Category string `json:"category"`
		Text     string `json:"text"`
	} `json:"daily"`
}

// AirQualityResponse Real-time air quality response
type AirQualityResponse struct {
	Code     string `json:"code"`
	Metadata struct {
		Tag string `json:"tag"`
	} `json:"metadata"`
	Indexes []struct {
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
	} `json:"indexes"`
	Pollutants []struct {
		Code          string `json:"code"`
		Name          string `json:"name"`
		FullName      string `json:"fullName"`
		Concentration struct {
			Value float64 `json:"value"`
			Unit  string  `json:"unit"`
		} `json:"concentration"`
		SubIndexes []struct {
			Code       string `json:"code"`
			Aqi        int    `json:"aqi"`
			AqiDisplay string `json:"aqiDisplay"`
		} `json:"subIndexes,omitempty"`
	} `json:"pollutants"`
	Stations []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"stations,omitempty"`
}

// AirQualityHourlyResponse Hourly air quality forecast response
type AirQualityHourlyResponse struct {
	Code     string `json:"code"`
	Metadata struct {
		Tag string `json:"tag"`
	} `json:"metadata"`
	Hours []struct {
		ForecastTime string `json:"forecastTime"`
		Indexes      []struct {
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
		} `json:"indexes"`
		Pollutants []struct {
			Code          string `json:"code"`
			Name          string `json:"name"`
			FullName      string `json:"fullName"`
			Concentration struct {
				Value float64 `json:"value"`
				Unit  string  `json:"unit"`
			} `json:"concentration"`
			SubIndexes []struct {
				Code       string `json:"code"`
				Aqi        int    `json:"aqi"`
				AqiDisplay string `json:"aqiDisplay"`
			} `json:"subIndexes,omitempty"`
		} `json:"pollutants"`
	} `json:"hours"`
}

// AirQualityDailyResponse Daily air quality forecast response
type AirQualityDailyResponse struct {
	Code     string `json:"code"`
	Metadata struct {
		Tag string `json:"tag"`
	} `json:"metadata"`
	Days []struct {
		ForecastStartTime string `json:"forecastStartTime"`
		ForecastEndTime   string `json:"forecastEndTime"`
		Indexes           []struct {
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
		} `json:"indexes"`
		Pollutants []struct {
			Code          string `json:"code"`
			Name          string `json:"name"`
			FullName      string `json:"fullName"`
			Concentration struct {
				Value float64 `json:"value"`
				Unit  string  `json:"unit"`
			} `json:"concentration"`
			SubIndexes []struct {
				Code       string `json:"code"`
				Aqi        int    `json:"aqi"`
				AqiDisplay string `json:"aqiDisplay"`
			} `json:"subIndexes,omitempty"`
		} `json:"pollutants"`
	} `json:"days"`
}
