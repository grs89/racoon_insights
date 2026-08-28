package geo

import (
	"math"
	"testing"
)

// tolerance for floating point comparisons
const epsilon = 0.001

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < epsilon
}

// ─────────────────────────────────────────────────────────────────────────────
// Known AWS regions
// ─────────────────────────────────────────────────────────────────────────────

func TestGetCoordinates_AWSKnownRegions(t *testing.T) {
	tests := []struct {
		region string
		wantLat float64
		wantLon float64
	}{
		{"us-east-1", 37.9268, -78.0249},
		{"us-west-2", 45.5231, -122.6765},
		{"eu-west-1", 53.3501, -6.2662},
		{"ap-northeast-1", 35.6762, 139.6503},
		{"sa-east-1", -23.5505, -46.6333},
	}

	for _, tc := range tests {
		t.Run(tc.region, func(t *testing.T) {
			lat, lon := GetCoordinates("aws", tc.region)
			if !almostEqual(lat, tc.wantLat) {
				t.Errorf("region %q: lat = %f, want %f", tc.region, lat, tc.wantLat)
			}
			if !almostEqual(lon, tc.wantLon) {
				t.Errorf("region %q: lon = %f, want %f", tc.region, lon, tc.wantLon)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Known Azure regions
// ─────────────────────────────────────────────────────────────────────────────

func TestGetCoordinates_AzureKnownRegions(t *testing.T) {
	tests := []struct {
		region  string
		wantLat float64
		wantLon float64
	}{
		{"eastus", 37.3719, -79.8164},
		{"westeurope", 52.3667, 4.9000},
		{"japaneast", 35.6762, 139.6503},
	}

	for _, tc := range tests {
		t.Run(tc.region, func(t *testing.T) {
			lat, lon := GetCoordinates("azure", tc.region)
			if !almostEqual(lat, tc.wantLat) {
				t.Errorf("region %q: lat = %f, want %f", tc.region, lat, tc.wantLat)
			}
			if !almostEqual(lon, tc.wantLon) {
				t.Errorf("region %q: lon = %f, want %f", tc.region, lon, tc.wantLon)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Provider-level global fallbacks
// ─────────────────────────────────────────────────────────────────────────────

func TestGetCoordinates_ProviderGlobalFallback(t *testing.T) {
	tests := []struct {
		provider string
		region   string
	}{
		{"github", "github-global"},
		{"gitlab", "gitlab-global"},
		{"cloudflare", "cloudflare-global"},
		{"google", "google-global"},
	}

	for _, tc := range tests {
		t.Run(tc.provider, func(t *testing.T) {
			lat, lon := GetCoordinates(tc.provider, tc.region)
			// Should return a valid non-zero coordinate
			if lat == 0 && lon == 0 {
				t.Errorf("provider %q region %q returned zero coordinates", tc.provider, tc.region)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Unknown region falls back gracefully
// ─────────────────────────────────────────────────────────────────────────────

func TestGetCoordinates_UnknownRegion(t *testing.T) {
	lat, lon := GetCoordinates("aws", "xx-unknownregion-99")
	// Should return some default coordinates (not NaN or panic)
	if math.IsNaN(lat) || math.IsNaN(lon) {
		t.Error("returned NaN coordinates for unknown region")
	}
}

func TestGetCoordinates_EmptyRegion(t *testing.T) {
	lat, lon := GetCoordinates("aws", "")
	// Should return some fallback (no panic)
	if math.IsNaN(lat) || math.IsNaN(lon) {
		t.Error("returned NaN for empty region")
	}
}

func TestGetCoordinates_EmptyProvider(t *testing.T) {
	lat, lon := GetCoordinates("", "us-east-1")
	if math.IsNaN(lat) || math.IsNaN(lon) {
		t.Error("returned NaN for empty provider")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Coordinate range validation (valid Earth coordinates)
// ─────────────────────────────────────────────────────────────────────────────

func TestGetCoordinates_ValidRange(t *testing.T) {
	regions := []struct {
		provider string
		region   string
	}{
		{"aws", "us-east-1"},
		{"aws", "eu-central-1"},
		{"azure", "eastus"},
		{"azure", "australiaeast"},
		{"google", "google-global"},
		{"github", "github-global"},
	}

	for _, tc := range regions {
		t.Run(tc.provider+"/"+tc.region, func(t *testing.T) {
			lat, lon := GetCoordinates(tc.provider, tc.region)
			if lat < -90 || lat > 90 {
				t.Errorf("%s/%s: lat %f out of range [-90,90]", tc.provider, tc.region, lat)
			}
			if lon < -180 || lon > 180 {
				t.Errorf("%s/%s: lon %f out of range [-180,180]", tc.provider, tc.region, lon)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Deterministic results (same input → same output)
// ─────────────────────────────────────────────────────────────────────────────

func TestGetCoordinates_Deterministic(t *testing.T) {
	lat1, lon1 := GetCoordinates("aws", "us-east-1")
	lat2, lon2 := GetCoordinates("aws", "us-east-1")

	if lat1 != lat2 || lon1 != lon2 {
		t.Errorf("non-deterministic results: (%f,%f) vs (%f,%f)", lat1, lon1, lat2, lon2)
	}
}
