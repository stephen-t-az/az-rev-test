package shipping

import "testing"

func TestZone(t *testing.T) {
	if got := Zone("Z3-12345"); got != "Z3" {
		t.Fatalf("Zone = %q", got)
	}
}
