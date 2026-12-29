package main

import (
	"path/filepath"
	"testing"
)

func TestGetCAROOTFor(t *testing.T) {
	envMap := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}

	t.Run("windows unset LocalAppData returns empty", func(t *testing.T) {
		got := getCAROOTFor("windows", envMap(map[string]string{}))
		if got != "" {
			t.Fatalf("getCAROOTFor(windows, empty) = %q, want empty string", got)
		}
	})

	t.Run("windows with LocalAppData", func(t *testing.T) {
		got := getCAROOTFor("windows", envMap(map[string]string{"LocalAppData": `/Users/alice/AppData/Local`}))
		want := filepath.Join(`/Users/alice/AppData/Local`, "mkcert")
		if got != want {
			t.Fatalf("getCAROOTFor(windows) = %q, want %q", got, want)
		}
	})

	t.Run("CAROOT override wins", func(t *testing.T) {
		got := getCAROOTFor("windows", envMap(map[string]string{"CAROOT": "/custom/ca"}))
		if got != "/custom/ca" {
			t.Fatalf("getCAROOTFor(windows, CAROOT) = %q, want /custom/ca", got)
		}
	})

	t.Run("unix unset HOME returns empty", func(t *testing.T) {
		if got := getCAROOTFor("linux", envMap(map[string]string{})); got != "" {
			t.Fatalf("getCAROOTFor(linux, empty) = %q, want empty string", got)
		}
		if got := getCAROOTFor("darwin", envMap(map[string]string{})); got != "" {
			t.Fatalf("getCAROOTFor(darwin, empty) = %q, want empty string", got)
		}
	})
}
