package leetcode

import "testing"

func TestLicenseKeyFormatting(t *testing.T) {
	if got := licenseKeyFormatting("5F3Z-2e-9-w", 4); got != "5F3Z-2E9W" {
		t.Errorf("licenseKeyFormatting(\"5F3Z-2e-9-w\", 4) = %v, want %v", got, "5F3Z-2E9W")
	}
	if got := licenseKeyFormatting("2-5g-3-J", 2); got != "2-5G-3J" {
		t.Errorf("licenseKeyFormatting(\"2-5g-3-J\", 2) = %v, want %v", got, "2-5G-3J")
	}
	if got := licenseKeyFormatting("---", 2); got != "" {
		t.Errorf("licenseKeyFormatting(\"---\", 2) = %v, want %v", got, "")
	}
}
