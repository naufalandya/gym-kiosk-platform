package main

import "testing"

func TestBoolEnv(t *testing.T) {
	t.Run("uses fallback when unset", func(t *testing.T) {
		t.Setenv("GYMOPS_SECURE_COOKIES_TEST", "")
		value, err := boolEnv("GYMOPS_SECURE_COOKIES_TEST", true)
		if err != nil || !value {
			t.Fatalf("expected true fallback, got value=%v err=%v", value, err)
		}
	})

	t.Run("accepts explicit false", func(t *testing.T) {
		t.Setenv("GYMOPS_SECURE_COOKIES_TEST", "false")
		value, err := boolEnv("GYMOPS_SECURE_COOKIES_TEST", true)
		if err != nil || value {
			t.Fatalf("expected false override, got value=%v err=%v", value, err)
		}
	})

	t.Run("rejects invalid values", func(t *testing.T) {
		t.Setenv("GYMOPS_SECURE_COOKIES_TEST", "sometimes")
		if _, err := boolEnv("GYMOPS_SECURE_COOKIES_TEST", true); err == nil {
			t.Fatal("expected invalid boolean to return an error")
		}
	})
}
