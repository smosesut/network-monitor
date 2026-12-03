package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"network-monitor/internal/alerts"
	"network-monitor/internal/auth"
	"network-monitor/internal/config"
	"network-monitor/internal/devices"
	"network-monitor/internal/storage"
	"network-monitor/internal/telemetry"
	"os"
	"os/signal"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	config := config.DefaultConfig()

	// Command-line inputs
	cfgPath := flag.String("config", "", "path to config file")
	devMode := flag.Bool("dev", false, "enable dev mode; reduces security requirements")

	flag.Parse()

	// If given a config file path, use that as default
	if *cfgPath != "" {
		err := config.Load(*cfgPath)
		if err != nil {
			log.Fatalln(err)
		}
	}

	if !*devMode {
		if config.Admin.Password == "changeme" {
			log.Fatalln("Must change default admin password for production")
		}
		if config.Server.Secret == "changeme" {
			log.Fatalln("Must change default JWT secret for production")
		}
		if config.Server.TLS == nil {
			log.Fatalln("Must have TLS enabled in production")
		}
	}

	// Init the SQLite DB
	db, err := storage.Open(config.Server.DB)
	if err != nil || db == nil {
		log.Fatalf("failed to open database: %v\n", err)
	} else {
		log.Printf("Opened database %s\n", config.Server.DB)
		storage.DB = db
		numAdmins, err := storage.CountAdmins(db)
		if err != nil {
			log.Fatalf("failed to ensure admin availability: %v", err)
		}
		if numAdmins < 1 {
			log.Println("Creating boot admin user")
			err = auth.BootstrapAdmin(db, config.Admin.Username, config.Admin.Password)
			if err != nil {
				log.Fatalf("failed to create boot admin user: %v", err)
			}
		}
	}

	// fill the JWT secret
	auth.InitJWT(config.Server.Secret)

	// Sync configured devices into the DB so alerts/events have a device_id.
	// Devices removed from config are kept so their history isn't lost.
	configuredDeviceIDs := make([]int64, 0, len(config.Devices))
	for _, devcfg := range config.Devices {
		id, err := storage.UpsertDevice(storage.DB, devcfg.Name, devcfg.Host, devcfg.Type)
		if err != nil {
			log.Fatalf("failed to sync device %s: %v\n", devcfg.Name, err)
		}
		configuredDeviceIDs = append(configuredDeviceIDs, id)
	}

	// Setup proxy to Prometheus database
	prometheusURL, err := url.Parse(fmt.Sprintf("http://%s:%d", config.Telemetry.Host, config.Telemetry.Port))
	if err != nil {
		log.Fatalf("Failed to parse PrometheusDB URL: %v\n", err)
	}
	proxy := httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetXForwarded()
			pr.SetURL(prometheusURL)
			pr.Out.URL.Path = "/api" + strings.TrimPrefix(pr.Out.URL.Path, "/api/metrics")
		},
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/me", auth.MeHandler)
	mux.HandleFunc("/api/login", auth.LoginHandler(config.Server.TLS))
	mux.HandleFunc("/api/logout", auth.LogoutHandler(config.Server.TLS))
	mux.HandleFunc("/api/refresh", auth.RefreshHandler(config.Server.TLS))

	// Authorized and permissioned paths
	mux.Handle("/api/metrics/", auth.AuthMiddleware(auth.RoleMiddleware(auth.UserRole)(proxy.ServeHTTP)))
	mux.Handle("/api/devices", auth.AuthMiddleware(auth.RoleMiddleware(auth.UserRole)(devices.DevicesHandler(storage.DB))))
	mux.Handle("GET /api/devices/configured", auth.AuthMiddleware(auth.RoleMiddleware(auth.UserRole)(devices.ConfiguredDeviceIDsHandler(configuredDeviceIDs))))
	mux.Handle("/api/alerts", auth.AuthMiddleware(auth.RoleMiddleware(auth.UserRole)(alerts.AlertsHandler(storage.DB))))
	mux.Handle("POST /api/alerts/{id}/ack", auth.AuthMiddleware(auth.RoleMiddleware(auth.UserRole)(alerts.AckHandler(storage.DB))))
	mux.HandleFunc("/api/user/{username}", auth.AuthMiddleware(auth.RoleMiddleware(auth.AdminRole)(auth.UserHandler)))

	// Handle HTML traffic
	mux.Handle("/", http.FileServer(http.Dir("./web")))

	if err := run(config, otelhttp.NewHandler(mux, "/")); err != nil {
		log.Fatalln(err)
	}
}

func run(config config.Config, handler http.Handler) error {
	// handle SIGINT (CTRL+C) gracefully
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// setup telemetry
	telemetryShutdown, err := telemetry.Init(ctx, config.Telemetry)
	if err != nil {
		return err
	}

	// connect remote devices
	for _, devcfg := range config.Devices {
		dev, err := devices.NewDevice(devcfg)
		if err != nil {
			return fmt.Errorf("device %s failed setup: %w", devcfg.Name, err)
		}
		log.Println("New device", dev.Name)
		go func(d *devices.Device) {
			if err := d.Watch(ctx, 15*time.Second); err != nil {
				// TODO: log error
			}
		}(dev)
	}

	// internal server Prometheus pushes alerts to (rules: deploy/prometheus/rules.yml).
	// Separate port so the unauthenticated receiver isn't reachable by the frontend.
	alertMux := http.NewServeMux()
	alertMux.Handle("/api/v2/alerts", alerts.ReceiverHandler(storage.DB))
	alertSrv := http.Server{
		Addr:         fmt.Sprintf("%s:%d", config.Server.Host, config.Server.AlertPort),
		BaseContext:  func(net.Listener) context.Context { return ctx },
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		Handler:      alertMux,
	}

	// handle telemetry shutdown
	defer func() {
		err = errors.Join(err, telemetryShutdown(ctx))
	}()

	// handle DB shutdown
	defer func() {
		log.Print("Closing database\n")
		err2 := storage.DB.Close()
		if err2 != nil {
			err = errors.Join(err, err2)
		}
	}()

	// config server
	srv := http.Server{
		Addr:         fmt.Sprintf("%s:%d", config.Server.Host, config.Server.Port),
		BaseContext:  func(net.Listener) context.Context { return ctx },
		ReadTimeout:  time.Second,
		WriteTimeout: 10 * time.Second,
		Handler:      handler,
	}

	// start HTTP server
	srvErr := make(chan error, 2)
	go func() {
		log.Printf("Starting internal alert receiver at http://%s/api/v2/alerts\n", alertSrv.Addr)
		srvErr <- alertSrv.ListenAndServe()
	}()
	go func() {
		if config.Server.TLS != nil {
			log.Printf("Starting HTTPS server at https://%s\n", srv.Addr)
			srvErr <- srv.ListenAndServeTLS(config.Server.TLS.CertFile, config.Server.TLS.KeyFile)
		} else {
			log.Printf("Starting HTTP (no TLS) server at http://%s\n", srv.Addr)
			srvErr <- srv.ListenAndServe()
		}
	}()

	// wait for interupt
	select {
	case err = <-srvErr:
		return err
	case <-ctx.Done():
		stop()
	}
	err = errors.Join(srv.Shutdown(ctx), alertSrv.Shutdown(ctx))
	return err
}
