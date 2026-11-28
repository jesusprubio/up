package internal

import (
	"strings"
	"testing"
)

func TestGuide(t *testing.T) {
	// Facts an agent needs, they must stay in the guide.
	tests := []struct{ name, want string }{
		{"count", "-c "},
		{"no stdin", "-nstd"},
		{"timeout", "-t "},
		{"summary", "-sum"},
		{"json", "-j"},
		{"single protocol", "-p "},
		{"dns resolver", "-dr "},
		{"exit ok", "`0`: at least one response"},
		{"exit no responses", "`2`: no responses"},
		{"exit error", "`1`: any other error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(Guide, tt.want) {
				t.Fatalf("guide does not mention %q", tt.want)
			}
		})
	}
}
