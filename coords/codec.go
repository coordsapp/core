package coords

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"strconv"
	"strings"
)

const (
	uriPrefix = "coords:l1:v1:"
	minLat    = -90.0
	maxLat    = 90.0
	minLng    = -180.0
	maxLng    = 180.0
	minAlt    = -500.0
	maxAlt    = 20000.0
)

var errInvalidURI = errors.New("invalid coords URI")

// Encode builds a canonical Coords v1 L1 URI from lat/lng/alt.
func Encode(lat, lng, alt float64) (string, error) {
	if err := validateBounds(lat, lng, alt); err != nil {
		return "", err
	}
	latCanonical, lngCanonical, altCanonical := canonicalize(lat, lng, alt)
	payload := canonicalPayload(latCanonical, lngCanonical, altCanonical)
	checksum := checksum(payload)
	return fmt.Sprintf("%s%s,%s,%s*%s", uriPrefix, latCanonical, lngCanonical, altCanonical, checksum), nil
}

// Decode parses and validates a Coords v1 L1 URI.
func Decode(uri string) (float64, float64, float64, error) {
	if !strings.HasPrefix(uri, uriPrefix) {
		return 0, 0, 0, errInvalidURI
	}
	rest := strings.TrimPrefix(uri, uriPrefix)
	parts := strings.Split(rest, "*")
	if len(parts) != 2 {
		return 0, 0, 0, errInvalidURI
	}
	coordPart := parts[0]
	checksumPart := strings.ToLower(parts[1])
	if len(checksumPart) != 8 {
		return 0, 0, 0, fmt.Errorf("%w: invalid checksum length", errInvalidURI)
	}
	if _, err := strconv.ParseUint(checksumPart, 16, 32); err != nil {
		return 0, 0, 0, fmt.Errorf("%w: checksum is not hex", errInvalidURI)
	}

	coords := strings.Split(coordPart, ",")
	if len(coords) != 3 {
		return 0, 0, 0, errInvalidURI
	}

	lat, err := strconv.ParseFloat(coords[0], 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("%w: invalid latitude", errInvalidURI)
	}
	lng, err := strconv.ParseFloat(coords[1], 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("%w: invalid longitude", errInvalidURI)
	}
	alt, err := strconv.ParseFloat(coords[2], 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("%w: invalid altitude", errInvalidURI)
	}
	if err := validateBounds(lat, lng, alt); err != nil {
		return 0, 0, 0, fmt.Errorf("%w: %v", errInvalidURI, err)
	}

	latCanonical, lngCanonical, altCanonical := canonicalize(lat, lng, alt)
	canonicalCoordPart := fmt.Sprintf("%s,%s,%s", latCanonical, lngCanonical, altCanonical)
	if coordPart != canonicalCoordPart {
		return 0, 0, 0, fmt.Errorf("%w: non-canonical coordinate encoding", errInvalidURI)
	}

	expected := checksum(canonicalPayload(latCanonical, lngCanonical, altCanonical))
	if checksumPart != expected {
		return 0, 0, 0, fmt.Errorf("%w: checksum mismatch", errInvalidURI)
	}

	return lat, lng, alt, nil
}

// validateBounds is accept-based (require the value to fall inside the
// range) rather than reject-based (fail if it falls outside the range).
// Under IEEE 754, every comparison against NaN is false, so a reject-based
// check like `lat < minLat || lat > maxLat` silently lets NaN through.
// The accept-based form correctly rejects NaN because `NaN >= min` is also
// false. Explicit math.IsNaN/math.IsInf guards are kept alongside it so the
// intent is unambiguous and doesn't depend on comparison semantics holding.
func validateBounds(lat, lng, alt float64) error {
	if math.IsNaN(lat) || math.IsInf(lat, 0) || !(lat >= minLat && lat <= maxLat) {
		return fmt.Errorf("latitude out of bounds: %f", lat)
	}
	if math.IsNaN(lng) || math.IsInf(lng, 0) || !(lng >= minLng && lng <= maxLng) {
		return fmt.Errorf("longitude out of bounds: %f", lng)
	}
	if math.IsNaN(alt) || math.IsInf(alt, 0) || !(alt >= minAlt && alt <= maxAlt) {
		return fmt.Errorf("altitude out of bounds: %f", alt)
	}
	return nil
}

func canonicalize(lat, lng, alt float64) (string, string, string) {
	return formatFixed(lat, 6), formatFixed(lng, 6), formatFixed(alt, 2)
}

func canonicalPayload(lat, lng, alt string) string {
	return fmt.Sprintf("v1|%s|%s|%s", lat, lng, alt)
}

func checksum(payload string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(payload))
	return fmt.Sprintf("%08x", h.Sum32())
}

func formatFixed(value float64, precision int) string {
	formatted := strconv.FormatFloat(value, 'f', precision, 64)
	if strings.HasPrefix(formatted, "-0") {
		trimmed := strings.TrimLeft(formatted[1:], "0.")
		if trimmed == "" {
			return formatted[1:]
		}
	}
	return formatted
}
