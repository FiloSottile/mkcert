package main

import "testing"

func TestFirefoxPathsIncludesESR(t *testing.T) {
	for _, p := range firefoxPaths {
		if p == "/usr/bin/firefox-esr" {
			return
		}
	}
	t.Fatalf("expected firefoxPaths to contain /usr/bin/firefox-esr, got %v", firefoxPaths)
}
