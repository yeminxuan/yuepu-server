package config

import (
	"os"
	"testing"
)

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

func TestProductionYAML(t *testing.T) {
	original := AppConfig
	t.Cleanup(func() { AppConfig = original })
	t.Chdir(t.TempDir())
	if err := os.Mkdir("conf", 0700); err != nil {
		t.Fatal(err)
	}
	data := "jwt:\n  secret: test-key\nredis:\n  password: test-password\nseaweedfs:\n  filer_url: http://weed:8888\n"
	if err := os.WriteFile("conf/config.production.yaml", []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RUN_MODE", "production")
	for _, v := range []string{"JWT_SECRET", "SEAWEEDFS_FILER_URL", "REDIS_PASSWORD"} {
		t.Setenv(v, "")
	}
	if err := LoadConfig(); err != nil {
		t.Fatal(err)
	}
	if AppConfig.JWT.Secret != "test-key" || AppConfig.Redis.Password != "test-password" || AppConfig.SeaweedFS.FilerURL != "http://weed:8888" {
		t.Fatal("YAML settings not loaded")
	}
	t.Setenv("JWT_SECRET", "override")
	t.Setenv("SEAWEEDFS_FILER_URL", "http://filer:8888")
	if err := LoadConfig(); err != nil {
		t.Fatal(err)
	}
	if AppConfig.JWT.Secret != "override" || AppConfig.SeaweedFS.FilerURL != "http://filer:8888" {
		t.Fatal("environment overrides not applied")
	}
}
