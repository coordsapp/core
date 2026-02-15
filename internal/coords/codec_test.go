package coords

import "testing"

func TestEncodeVectors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		lat      float64
		lng      float64
		alt      float64
		expected string
	}{
		{37.7749, -122.4194, 15.25, "coords:l1:v1:37.774900,-122.419400,15.25*1c86401e"},
		{0, 0, 0, "coords:l1:v1:0.000000,0.000000,0.00*8922cf52"},
		{-33.8688, 151.2093, 58.70, "coords:l1:v1:-33.868800,151.209300,58.70*905f6970"},
		{48.8566, 2.3522, 35.40, "coords:l1:v1:48.856600,2.352200,35.40*ae6c07e1"},
	}

	for _, tc := range tests {
		got, err := Encode(tc.lat, tc.lng, tc.alt)
		if err != nil {
			t.Fatalf("Encode(%f,%f,%f) failed: %v", tc.lat, tc.lng, tc.alt, err)
		}
		if got != tc.expected {
			t.Fatalf("Encode(%f,%f,%f) = %s, want %s", tc.lat, tc.lng, tc.alt, got, tc.expected)
		}
	}
}

func TestDecodeVectors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		uri string
	}{
		{"coords:l1:v1:37.774900,-122.419400,15.25*1c86401e"},
		{"coords:l1:v1:0.000000,0.000000,0.00*8922cf52"},
		{"coords:l1:v1:-33.868800,151.209300,58.70*905f6970"},
	}

	for _, tc := range tests {
		if _, _, _, err := Decode(tc.uri); err != nil {
			t.Fatalf("Decode(%s) failed: %v", tc.uri, err)
		}
	}
}

func TestDecodeRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	tests := []string{
		"coords:l1:v1:37.774900,-122.419400,15.25*1c86401f",
		"coords:l1:v1:90.100000,0.000000,0.00*2ca9e8f2",
		"coords:l1:v1:37.7749,-122.4194,15.2*beefbeef",
		"coords:l1:v1:37.774900,-122.419400,15.25",
		"coords:l1:v1:37.774900,-122.419400*deadbeef",
	}

	for _, tc := range tests {
		if _, _, _, err := Decode(tc); err == nil {
			t.Fatalf("Decode(%s) unexpectedly succeeded", tc)
		}
	}
}

func TestEncodeRejectsOutOfBounds(t *testing.T) {
	t.Parallel()

	if _, err := Encode(91, 0, 0); err == nil {
		t.Fatalf("expected latitude out-of-bounds error")
	}
	if _, err := Encode(0, 181, 0); err == nil {
		t.Fatalf("expected longitude out-of-bounds error")
	}
	if _, err := Encode(0, 0, 25000); err == nil {
		t.Fatalf("expected altitude out-of-bounds error")
	}
}
