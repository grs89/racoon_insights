package security

import (
	"context"
	"strings"
	"testing"
)

func TestValidateURLAntiSSRF_ValidURLs(t *testing.T) {
	valid := []string{
		"https://hooks.slack.com/services/T00/B00/X00",
		"https://outlook.office.com/webhook/xxx",
		"https://discord.com/api/webhooks/123/abc",
		"http://example.com/alerts",
	}

	for _, u := range valid {
		t.Run(u, func(t *testing.T) {
			err := ValidateURLAntiSSRF(context.Background(), u)
			if err != nil {
				t.Errorf("expected URL %q to pass SSRF check, got: %v", u, err)
			}
		})
	}
}

func TestValidateURLAntiSSRF_BlockedSchemes(t *testing.T) {
	blocked := []string{
		"file:///etc/passwd",
		"gopher://127.0.0.1:6379/_",
		"ftp://ftp.example.com/file",
		"javascript:alert(1)",
		"data:text/plain;base64,SGVsbG8=",
	}

	for _, u := range blocked {
		t.Run(u, func(t *testing.T) {
			err := ValidateURLAntiSSRF(context.Background(), u)
			if err == nil {
				t.Errorf("expected scheme %q to be blocked", u)
			}
		})
	}
}

func TestValidateURLAntiSSRF_BlockedInternalAndMetadata(t *testing.T) {
	blocked := []string{
		"http://localhost:8080/api/config",
		"http://127.0.0.1:5432",
		"http://169.254.169.254/latest/meta-data/",
		"http://metadata.google.internal/computeMetadata/v1/",
		"http://service.internal/admin",
		"http://router.local/status",
	}

	for _, u := range blocked {
		t.Run(u, func(t *testing.T) {
			err := ValidateURLAntiSSRF(context.Background(), u)
			if err == nil {
				t.Errorf("expected restricted host in %q to be blocked", u)
			}
		})
	}
}

func TestValidateURLAntiSSRF_BypassForTests(t *testing.T) {
	ctx := WithBypassSSRF(context.Background())
	err := ValidateURLAntiSSRF(ctx, "http://127.0.0.1:8080/internal")
	if err != nil {
		t.Errorf("expected bypass to succeed, got: %v", err)
	}
}

func TestValidateURLAntiSSRF_EmptyAndMalformed(t *testing.T) {
	if err := ValidateURLAntiSSRF(context.Background(), ""); err == nil {
		t.Error("expected error for empty URL")
	}
	if err := ValidateURLAntiSSRF(context.Background(), "   "); err == nil {
		t.Error("expected error for whitespace URL")
	}
}

func TestMaskSecret(t *testing.T) {
	cases := []struct {
		input    string
		contains string
	}{
		{"https://hooks.slack.com/services/T00/B00/SECRET123456", "••••••••"},
		{"supersecretpassword123", "••••••••"},
		{"short", "••••••••"},
		{"", ""},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			got := MaskSecret(tc.input)
			if tc.contains != "" && !strings.Contains(got, tc.contains) {
				t.Errorf("MaskSecret(%q) = %q; expected to contain %q", tc.input, got, tc.contains)
			}
			// Must never reveal full secret
			if tc.input != "" && got == tc.input {
				t.Errorf("MaskSecret(%q) did not mask anything", tc.input)
			}
		})
	}
}

func TestComputeHMACSHA256(t *testing.T) {
	secret := "my-shared-secret"
	payload := []byte(`{"event":"test"}`)

	sig := ComputeHMACSHA256(secret, payload)
	if !strings.HasPrefix(sig, "sha256=") {
		t.Errorf("expected signature to start with 'sha256=', got: %s", sig)
	}

	// Deterministic test
	sig2 := ComputeHMACSHA256(secret, payload)
	if sig != sig2 {
		t.Errorf("HMAC not deterministic: %s vs %s", sig, sig2)
	}

	// Different secret produces different signature
	sig3 := ComputeHMACSHA256("other-secret", payload)
	if sig == sig3 {
		t.Error("different secrets should produce different signatures")
	}
}
