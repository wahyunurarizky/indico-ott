package config

import "os"

type Config struct {
	Port           string
	NetplayBaseURL string
	NetplayAPIKey  string
	DisneyBaseURL  string
	SmsLink        string
}

func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		NetplayBaseURL: getEnv("NETPLAY_BASE_URL", "https://ctazh5lrhe.execute-api.ap-southeast-3.amazonaws.com/dev"),
		NetplayAPIKey:  getEnv("NETPLAY_API_KEY", "ed828890-9eb3-4e8d-98e6-84f215728fe5"),
		DisneyBaseURL:  getEnv("DISNEPLAY_BASE_URL", "https://api.disneplay.example.com"),
		SmsLink:        getEnv("SMS_LINK", "https://example.com/sms-link"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
