package wiki

import "testing"

func TestValidateBucketName_UnsafeNamesRejected(t *testing.T) {
	cases := []string{
		"",
		"   ",
		"-h",
		"-",
		"--help",
		"a/b",
		"a\\b",
		".",
		"..",
		"wiki",
		"Wiki",
		"index.md",
		"INDEX.MD",
	}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			if err := validateBucketName(name); err == nil {
				t.Fatalf("validateBucketName(%q): expected error, got nil", name)
			}
		})
	}
}

func TestValidateBucketName_OrdinaryNamesAccepted(t *testing.T) {
	names := []string{
		"content-ideas",
		"social-media",
		"facts",
		"raw",
		"research",
		"tickets",
		"under_scored",
		"has123digits",
		"MixedCase",
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			if err := validateBucketName(name); err != nil {
				t.Fatalf("validateBucketName(%q): unexpected error: %v", name, err)
			}
		})
	}
}
