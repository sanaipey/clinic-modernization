// Package config loads runtime configuration from environment variables.
// Secrets have no defaults: a missing password is a startup error, never a
// silently-used fallback.
package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

// Config is the complete runtime configuration of the API.
type Config struct {
	HTTPPort        int
	LogLevel        string
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
	DB              DBConfig
}

// DBConfig describes the (read-only) runtime database connection.
type DBConfig struct {
	Host            string
	Port            int
	Name            string
	User            string
	Password        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DSN builds a go-sql-driver/mysql DSN. FormatDSN escapes values correctly,
// which hand-built string concatenation would not.
func (c DBConfig) DSN() string {
	mc := mysql.NewConfig()
	mc.User = c.User
	mc.Passwd = c.Password
	mc.Net = "tcp"
	mc.Addr = fmt.Sprintf("%s:%d", c.Host, c.Port)
	mc.DBName = c.Name
	mc.ParseTime = true
	mc.Loc = time.UTC
	mc.Collation = "utf8mb4_0900_ai_ci"
	mc.Timeout = 5 * time.Second
	mc.ReadTimeout = 30 * time.Second
	mc.WriteTimeout = 30 * time.Second
	return mc.FormatDSN()
}

// String is safe to log: the password is redacted.
func (c DBConfig) String() string {
	return fmt.Sprintf("mysql://%s:***@%s:%d/%s", c.User, c.Host, c.Port, c.Name)
}

// Load reads configuration using getenv (os.Getenv in production, a map in tests).
func Load(getenv func(string) string) (Config, error) {
	var errs []error
	l := loader{getenv: getenv, errs: &errs}

	cfg := Config{
		HTTPPort:        l.int("WORKBENCH_HTTP_PORT", 8081),
		LogLevel:        strings.ToLower(l.str("WORKBENCH_LOG_LEVEL", "info")),
		RequestTimeout:  l.duration("WORKBENCH_REQUEST_TIMEOUT", 5*time.Second),
		ShutdownTimeout: l.duration("WORKBENCH_SHUTDOWN_TIMEOUT", 10*time.Second),
		DB: DBConfig{
			Host:            l.str("WORKBENCH_DB_HOST", "127.0.0.1"),
			Port:            l.int("WORKBENCH_DB_PORT", 3306),
			Name:            l.str("WORKBENCH_DB_NAME", "clinic_workbench"),
			User:            l.required("WORKBENCH_DB_USER"),
			Password:        l.required("WORKBENCH_DB_PASSWORD"),
			MaxOpenConns:    l.int("WORKBENCH_DB_MAX_OPEN_CONNS", 10),
			MaxIdleConns:    l.int("WORKBENCH_DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: l.duration("WORKBENCH_DB_CONN_MAX_LIFETIME", 30*time.Minute),
		},
	}

	if cfg.HTTPPort < 1 || cfg.HTTPPort > 65535 {
		errs = append(errs, fmt.Errorf("WORKBENCH_HTTP_PORT must be 1-65535"))
	}
	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("WORKBENCH_LOG_LEVEL must be debug, info, warn or error"))
	}
	if cfg.RequestTimeout <= 0 || cfg.ShutdownTimeout <= 0 {
		errs = append(errs, fmt.Errorf("timeouts must be positive"))
	}
	if cfg.DB.MaxOpenConns < 1 || cfg.DB.MaxIdleConns < 0 || cfg.DB.MaxIdleConns > cfg.DB.MaxOpenConns {
		errs = append(errs, fmt.Errorf("DB pool: need MAX_OPEN_CONNS >= 1 and 0 <= MAX_IDLE_CONNS <= MAX_OPEN_CONNS"))
	}
	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("invalid configuration: %w", err)
	}
	return cfg, nil
}

type loader struct {
	getenv func(string) string
	errs   *[]error
}

func (l loader) str(key, def string) string {
	if v := strings.TrimSpace(l.getenv(key)); v != "" {
		return v
	}
	return def
}

func (l loader) required(key string) string {
	v := l.getenv(key)
	if v == "" {
		*l.errs = append(*l.errs, fmt.Errorf("%s is required", key))
	}
	return v
}

func (l loader) int(key string, def int) int {
	v := strings.TrimSpace(l.getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		*l.errs = append(*l.errs, fmt.Errorf("%s must be an integer", key))
	}
	return n
}

func (l loader) duration(key string, def time.Duration) time.Duration {
	v := strings.TrimSpace(l.getenv(key))
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		*l.errs = append(*l.errs, fmt.Errorf("%s must be a duration such as 5s or 1m", key))
	}
	return d
}
