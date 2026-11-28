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
		{"exit no responses", "`2`"},
		{"exit error", "`1`"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(Guide, tt.want) {
				t.Fatalf("guide does not mention %q", tt.want)
			}
		})
	}
}
