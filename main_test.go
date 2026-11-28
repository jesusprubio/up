package main

import "testing"

func TestAppVersion(t *testing.T) {
	tests := []struct {
		name, version, want string
	}{
		{"set at build time", "1.5.0", "1.5.0"},
		// Tests have no module version.
		{"not set", "", "dev"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := version
			t.Cleanup(func() { version = old })
			version = tt.version
			if got := appVersion(); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
