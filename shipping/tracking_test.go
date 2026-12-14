package shipping

import "testing"

func TestTrackingID(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "https://carrier.example/track/ABC123", want: "ABC123"},
		{input: "ABC123", want: "ABC123"},
		{input: "https://carrier.example/track/", want: ""},
	}

	for _, tc := range tests {
		got := TrackingID(tc.input)
		if got != tc.want {
			t.Errorf("TrackingID(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}