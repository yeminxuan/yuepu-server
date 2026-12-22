package config

import "testing"

func TestRunMode(t *testing.T) {
	original := AppConfig
	t.Cleanup(func() { AppConfig = original })
	for _, mode := range []string{"docker", "dev", "prod", "test"} {
		t.Setenv("RUN_MODE", mode)
		if LoadConfig() == nil {
			t.Fatalf("unexpectedly accepted %q", mode)
		}
	}
	for mode, expected := range map[string]string{"": "development", "development": "development", "production": "production"} {
		t.Setenv("RUN_MODE", mode)
		if err := LoadConfig(); err != nil {
			t.Fatal(err)
		}
		if AppConfig.RunMode != expected {
			t.Fatalf("mode %q loaded as %q", mode, AppConfig.RunMode)
		}
	}
}
