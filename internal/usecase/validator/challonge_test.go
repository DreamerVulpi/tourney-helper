package validator

import "testing"

func TestChallongePlatformValidate(t *testing.T) {
	validator := NewValidator()

	valid := []string{
		"https://challonge.com/test-cup",
		"https://www.challonge.com/test_cup/",
		"https://challonge.com/en/test-cup",
		"https://challonge.com/ru/test-cup",
	}
	for _, rawURL := range valid {
		result := validator.ValidateURL(rawURL)
		if !result.Valid || result.Platform != "challonge" {
			t.Fatalf("%s: got %+v", rawURL, result)
		}
	}

	invalid := []string{
		"https://challonge.com/",
		"https://challonge.com/en/",
		"https://challonge.com/en/test-cup/extra",
		"https://community.challonge.com/test-cup",
	}
	for _, rawURL := range invalid {
		result := validator.ValidateURL(rawURL)
		if result.Valid {
			t.Fatalf("%s: got %+v", rawURL, result)
		}
	}
}
