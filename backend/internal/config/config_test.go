package config

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func validEnv() map[string]string {
	return map[string]string{"WORKBENCH_DB_USER": "reader", "WORKBENCH_DB_PASSWORD": "s3cret-value"}
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(validEnv()))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HTTPPort != 8081 || cfg.RequestTimeout != 5*time.Second || cfg.DB.Port != 3306 || cfg.DB.Name != "clinic_workbench" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadRequiresCredentials(t *testing.T) {
	_, err := Load(env(map[string]string{}))
	if err == nil {
		t.Fatal("expected error when DB credentials are missing")
	}
	for _, key := range []string{"WORKBENCH_DB_USER", "WORKBENCH_DB_PASSWORD"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error %q should mention %s", err, key)
		}
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	cases := map[string]string{
		"WORKBENCH_HTTP_PORT":         "not-a-number",
		"WORKBENCH_REQUEST_TIMEOUT":   "5 parsecs",
		"WORKBENCH_LOG_LEVEL":         "verbose",
		"WORKBENCH_DB_MAX_IDLE_CONNS": "99",
	}
	for key, val := range cases {
		t.Run(key, func(t *testing.T) {
			m := validEnv()
			m[key] = val
			if _, err := Load(env(m)); err == nil {
				t.Fatalf("expected error for %s=%q", key, val)
			}
		})
	}
}

func TestSecretsNeverAppearInStringOrErrors(t *testing.T) {
	m := validEnv()
	m["WORKBENCH_HTTP_PORT"] = "bad"
	_, err := Load(env(m))
	if err == nil || strings.Contains(err.Error(), "s3cret-value") {
		t.Fatalf("error must not contain the password: %v", err)
	}
	cfg, _ := Load(env(validEnv()))
	if strings.Contains(cfg.DB.String(), "s3cret-value") {
		t.Fatal("DBConfig.String() leaked the password")
	}
}

func TestDSN(t *testing.T) {
	cfg, _ := Load(env(validEnv()))
	dsn := cfg.DB.DSN()
	for _, want := range []string{"parseTime=true", "tcp(127.0.0.1:3306)", "/clinic_workbench"} {
		if !strings.Contains(dsn, want) {
			t.Errorf("DSN %q missing %q", dsn, want)
		}
	}
}
