package config

import (
	"strings"
	"testing"
)

const testURL = "postgres://app:app@localhost:5433/train"

func setEnv(t *testing.T, appEnv, port, postgresURL string) {
	t.Helper()
	t.Setenv("APP_ENV", appEnv)
	t.Setenv("PORT", port)
	t.Setenv("POSTGRES_URL", postgresURL)
}

func TestLoad(t *testing.T) {
	setEnv(t, "production", "9000", testURL)

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := Config{Env: "production", PostgresURL: testURL, Port: 9000}
	if *got != want {
		t.Errorf("Load() = %+v, want %+v", *got, want)
	}
}

func TestLoadInvalid(t *testing.T) {
	tests := []struct {
		name                      string
		appEnv, port, postgresURL string
		wantErr                   string
	}{
		{name: "missing APP_ENV", port: "8080", postgresURL: testURL, wantErr: "Env"},
		{name: "missing PORT", appEnv: "development", postgresURL: testURL, wantErr: "Port"},
		{name: "missing POSTGRES_URL", appEnv: "development", port: "8080", wantErr: "PostgresURL"},
		{name: "unknown APP_ENV", appEnv: "prod", port: "8080", postgresURL: testURL, wantErr: "Env"},
		{name: "PORT not a number", appEnv: "development", port: "http", postgresURL: testURL, wantErr: "Port"},
		{name: "PORT out of range", appEnv: "development", port: "70000", postgresURL: testURL, wantErr: "Port"},
		{name: "POSTGRES_URL not a URL", appEnv: "development", port: "8080", postgresURL: "localhost", wantErr: "PostgresURL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.appEnv, tt.port, tt.postgresURL)

			_, err := Load()
			if err == nil {
				t.Fatal("Load() error = nil, want an error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Load() error = %q, want it to mention %s", err, tt.wantErr)
			}
		})
	}
}
