package rules

import (
	"strings"
	"testing"
)

func TestIsPassword(t *testing.T) {
	for length, want := range map[int]bool{0: false, 7: false, 8: true, 72: true, 73: false} {
		if got := IsPassword(strings.Repeat("x", length)); got != want {
			t.Errorf("%d bytes: %v", length, got)
		}
	}
}
