package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func configEnv(t *testing.T) map[string]bool {
	t.Helper()
	fields := reflect.TypeOf(Config{})
	keys := map[string]bool{}
	for i := 0; i < fields.NumField(); i++ {
		key := fields.Field(i).Tag.Get("mapstructure")
		keys[key] = true
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal("cannot isolate test environment")
		}
	}
	values := map[string]string{
		"DB_URL":                "postgres://test:test@localhost:5432/review?sslmode=disable",
		"JWT_SECRET":            strings.Repeat("test-only-", 4),
		"RABBITMQ_URL":          "amqp://test:test@localhost:5672/",
		"STRIPE_SECRET_KEY":     "test-only-stripe-secret",
		"STRIPE_WEBHOOK_SECRET": "test-only-webhook-secret",
	}
	for key, value := range values {
		if keys[key] {
			t.Setenv(key, value)
		}
	}
	return keys
}

func TestEnvironmentOnlyAndNoStaleState(t *testing.T) {
	configEnv(t)
	path := filepath.Join(t.TempDir(), ".env")
	t.Setenv("APP_PORT", "19001")
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("environment-only config failed: %v", err)
	}
	if cfg.AppPort != "19001" {
		t.Fatal("environment-only port was not loaded")
	}
	if cfg.RabbitMQExchange != "ecommerce.events" {
		t.Fatal("default exchange differs from the root Compose stack")
	}
	t.Setenv("RABBITMQ_EXCHANGE", "test.custom.exchange")
	t.Setenv("APP_PORT", "19002")
	cfg, err = loadConfig(path)
	if err != nil || cfg.AppPort != "19002" {
		t.Fatal("loader retained previous state")
	}
	if cfg.RabbitMQExchange != "test.custom.exchange" {
		t.Fatal("configured exchange was not loaded")
	}
}

func TestFileFallbackAndEnvironmentPrecedence(t *testing.T) {
	configEnv(t)
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("APP_PORT=19001\nJWT_SECRET="+strings.Repeat("file-only-", 4)+"\n"), 0600); err != nil {
		t.Fatal("cannot write fixture")
	}
	cfg, err := loadConfig(path)
	if err != nil || cfg.AppPort != "19001" {
		t.Fatal("file fallback failed")
	}
	t.Setenv("APP_PORT", "19002")
	cfg, err = loadConfig(path)
	if err != nil || cfg.AppPort != "19002" {
		t.Fatal("environment did not override file")
	}
	t.Setenv("JWT_SECRET", "")
	if _, err := loadConfig(path); err == nil {
		t.Fatal("empty environment secret fell back to file")
	}
}

func TestRejectInvalidConfigurationWithoutExposingValues(t *testing.T) {
	cases := []struct{ key, value string }{
		{"JWT_SECRET", ""}, {"JWT_SECRET", "short-private-marker"},
		{"JWT_SECRET", "replace_me_with_a_random_secret_of_at_least_32_bytes"},
		{"APP_PORT", "0"}, {"APP_PORT", "65536"}, {"APP_PORT", "private-marker"},
		{"DB_URL", "postgres://user:private-marker@%/db"},
		{"DB_URL", "https://localhost/db"}, {"DB_URL", "postgres://localhost"},
		{"RABBITMQ_URL", ""}, {"RABBITMQ_URL", "https://localhost"},
		{"RABBITMQ_EXCHANGE", ""},
		{"AUTH_GRPC_ADDRESS", "localhost"}, {"GRPC_PORT", "-1"},
		{"STRIPE_SECRET_KEY", ""}, {"STRIPE_WEBHOOK_SECRET", "replace_me_private-marker"},
		{"STRIPE_CURRENCY", "US1"}, {"APP_DEBUG", "private-marker"},
	}
	for _, tc := range cases {
		t.Run(tc.key+"/"+string(rune(len(tc.value)+65)), func(t *testing.T) {
			keys := configEnv(t)
			if !keys[tc.key] {
				t.Skip("field does not apply to this service")
			}
			t.Setenv(tc.key, tc.value)
			_, err := loadConfig(filepath.Join(t.TempDir(), ".env"))
			if err == nil {
				t.Fatalf("invalid %s was accepted", tc.key)
			}
			if strings.Contains(err.Error(), "private-marker") {
				t.Fatal("configuration error exposed an input value")
			}
		})
	}
}

func TestMalformedFileDoesNotExposeInput(t *testing.T) {
	configEnv(t)
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("APP_DEBUG=private-marker\nAPP_PORT=private-marker\n"), 0600); err != nil {
		t.Fatal("cannot write fixture")
	}
	_, err := loadConfig(path)
	if err == nil {
		t.Fatal("invalid file was accepted")
	}
	if strings.Contains(err.Error(), "private-marker") {
		t.Fatal("error exposed file input")
	}
}

func TestLegacyDatabaseConfigRequiresPassword(t *testing.T) {
	keys := configEnv(t)
	if !keys["DB_PASSWORD"] {
		t.Skip("service uses DB_URL only")
	}
	t.Setenv("DB_URL", "")
	path := filepath.Join(t.TempDir(), ".env")
	if _, err := loadConfig(path); err == nil {
		t.Fatal("missing database password was accepted")
	}
	t.Setenv("DB_PASSWORD", "test-only-password")
	if _, err := loadConfig(path); err != nil {
		t.Fatalf("legacy database settings rejected: %v", err)
	}
}
