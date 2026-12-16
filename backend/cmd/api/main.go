// Command api runs the Workbench's read-only REST API.
//
//	api                 start the server (configuration from WORKBENCH_* env vars)
//	api -healthcheck    probe GET /health on localhost and exit 0/1 (used by the
//	                    container HEALTHCHECK; the runtime image has no curl/wget)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"clinic-modernization/backend/internal/config"
	"clinic-modernization/backend/internal/httpapi"
	"clinic-modernization/backend/internal/logging"
	mysqlrepo "clinic-modernization/backend/internal/repository/mysql"
	"clinic-modernization/backend/internal/service"
)

// version is overridable at build time: -ldflags "-X main.version=..."
var version = "dev"

func main() {
	healthcheck := flag.Bool("healthcheck", false, "probe the local /health endpoint and exit")
	flag.Parse()
	if *healthcheck {
		os.Exit(probe())
	}
	os.Exit(run())
}

func run() int {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err) // config errors never contain secret values
		return 2
	}
	log := logging.New(cfg.LogLevel, os.Stdout)

	db, err := mysqlrepo.Open(cfg.DB)
	if err != nil {
		log.Error("database pool setup failed", "error", err.Error())
		return 1
	}
	defer db.Close()
	store := mysqlrepo.NewStore(db)

	srv := &http.Server{
		Addr: ":" + strconv.Itoa(cfg.HTTPPort),
		Handler: httpapi.NewHandler(httpapi.Deps{
			Service: service.NewPatientService(store), Ready: store, Logger: log,
			RequestTimeout: cfg.RequestTimeout, Version: version,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      cfg.RequestTimeout + 5*time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	// Graceful shutdown: on SIGINT/SIGTERM stop accepting connections, let
	// in-flight requests finish (up to ShutdownTimeout), then close the DB pool.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Info("server starting", "addr", srv.Addr, "db", cfg.DB.String(), "version", version)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "error", err.Error())
			return 1
		}
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", "error", err.Error())
		return 1
	}
	log.Info("server stopped")
	return 0
}

func probe() int {
	port := os.Getenv("WORKBENCH_HTTP_PORT")
	if port == "" {
		port = "8081"
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/health")
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "healthcheck: status", resp.StatusCode)
		return 1
	}
	return 0
}
