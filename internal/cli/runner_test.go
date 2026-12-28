package cli

import (
	"testing"
)

func TestCapitalize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"capitalized word", "Hello", "Hello"},
		{"lowercase word", "hello", "Hello"},
		{"starts with digit", "1234hello", "1234hello"},
		{"single letter", "h", "H"},
		{"empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := capitalize(tt.in)
			if result != tt.want {
				t.Errorf("got %q, want %q", result, tt.want)
			}
		})
	}
}
