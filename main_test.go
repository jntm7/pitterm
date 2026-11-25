package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// env builds a getenv function from a map.
func env(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := loadConfig(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	want := config{
		apiBaseURL:     "https://api.openf1.org/v1",
		profileBaseURL: "https://api.jolpi.ca",
		timeout:        10 * time.Second,
		cacheTTL:       30 * time.Minute,
	}
	if cfg != want {
		t.Errorf("defaults = %+v, want %+v", cfg, want)
	}
}

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		vars    map[string]string
		wantErr []string // substrings of the error; empty means valid
	}{
		{"all valid", map[string]string{
			"PITTERM_API_BASE_URL":                "http://localhost:8080/v1",
			"PITTERM_DRIVER_PROFILE_API_BASE_URL": "https://example.com",
			"PITTERM_REQUEST_TIMEOUT_SECONDS":     "3",
			"PITTERM_CACHE_TTL_MINUTES":           "1",
		}, nil},
		{"relative api url", map[string]string{"PITTERM_API_BASE_URL": "/v1"}, []string{"PITTERM_API_BASE_URL", "absolute"}},
		{"api url without scheme", map[string]string{"PITTERM_API_BASE_URL": "api.openf1.org/v1"}, []string{"PITTERM_API_BASE_URL"}},
		{"api url wrong scheme", map[string]string{"PITTERM_API_BASE_URL": "ftp://example.com"}, []string{"PITTERM_API_BASE_URL"}},
		{"api url no host", map[string]string{"PITTERM_API_BASE_URL": "https://"}, []string{"PITTERM_API_BASE_URL"}},
		{"bad profile url", map[string]string{"PITTERM_DRIVER_PROFILE_API_BASE_URL": "nope"}, []string{"PITTERM_DRIVER_PROFILE_API_BASE_URL"}},
		{"zero timeout", map[string]string{"PITTERM_REQUEST_TIMEOUT_SECONDS": "0"}, []string{"PITTERM_REQUEST_TIMEOUT_SECONDS", "above 0"}},
		{"negative timeout", map[string]string{"PITTERM_REQUEST_TIMEOUT_SECONDS": "-5"}, []string{"PITTERM_REQUEST_TIMEOUT_SECONDS"}},
		{"non-numeric timeout", map[string]string{"PITTERM_REQUEST_TIMEOUT_SECONDS": "ten"}, []string{"PITTERM_REQUEST_TIMEOUT_SECONDS", `"ten"`}},
		{"zero ttl", map[string]string{"PITTERM_CACHE_TTL_MINUTES": "0"}, []string{"PITTERM_CACHE_TTL_MINUTES"}},
		{"fractional ttl", map[string]string{"PITTERM_CACHE_TTL_MINUTES": "1.5"}, []string{"PITTERM_CACHE_TTL_MINUTES"}},
		{"every problem is reported", map[string]string{
			"PITTERM_API_BASE_URL":            "x",
			"PITTERM_REQUEST_TIMEOUT_SECONDS": "0",
		}, []string{"PITTERM_API_BASE_URL", "PITTERM_REQUEST_TIMEOUT_SECONDS"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := loadConfig(env(tc.vars))
			if len(tc.wantErr) == 0 {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("want an error, got none")
			}
			for _, want := range tc.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q missing %q", err, want)
				}
			}
		})
	}
}

func TestRunFlags(t *testing.T) {
	// a broken environment must not stop --version or --help
	bad := env(map[string]string{"PITTERM_API_BASE_URL": "x"})
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{"version", []string{"--version"}, 0, "pitterm dev\n", ""},
		{"short version", []string{"-v"}, 0, "pitterm dev\n", ""},
		{"help", []string{"--help"}, 0, "PITTERM_CACHE_TTL_MINUTES", ""},
		{"short help", []string{"-h"}, 0, "PITTERM_API_BASE_URL", ""},
		{"unknown flag", []string{"--bogus"}, 2, "", "unknown argument"},
		{"invalid config", nil, 1, "", "PITTERM_API_BASE_URL"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, bad, &stdout, &stderr)
			if code != tc.wantCode {
				t.Errorf("exit code = %d, want %d", code, tc.wantCode)
			}
			if !strings.Contains(stdout.String(), tc.wantStdout) {
				t.Errorf("stdout = %q, want it to contain %q", stdout.String(), tc.wantStdout)
			}
			if !strings.Contains(stderr.String(), tc.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tc.wantStderr)
			}
		})
	}
}
