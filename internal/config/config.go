package config

import "os"

const defaultHTTPAddr = ":8080"

// Config contains runtime settings for the API process.
type Config struct {
	HTTPAddr string
	MySQLDSN string
}

// Load reads runtime settings from the environment.
func Load() Config {
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = defaultHTTPAddr
	}

	return Config{
		HTTPAddr: address,
		MySQLDSN: os.Getenv("MYSQL_DSN"),
	}
}
