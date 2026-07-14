package config

import "testing"

func TestLoadUsesDefaultHTTPAddress(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")

	configuration := Load()

	if configuration.HTTPAddr != ":8080" {
		t.Fatalf("HTTPAddr = %q, want %q", configuration.HTTPAddr, ":8080")
	}
}

func TestLoadUsesHTTPAddressFromEnvironment(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":9090")

	configuration := Load()

	if configuration.HTTPAddr != ":9090" {
		t.Fatalf("HTTPAddr = %q, want %q", configuration.HTTPAddr, ":9090")
	}
}

func TestLoadReadsMySQLDSN(t *testing.T) {
	t.Setenv("MYSQL_DSN", "user:password@tcp(127.0.0.1:3306)/idc_platform")

	configuration := Load()

	if configuration.MySQLDSN != "user:password@tcp(127.0.0.1:3306)/idc_platform" {
		t.Fatalf("MySQLDSN = %q, want configured DSN", configuration.MySQLDSN)
	}
}
