package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"network-monitor/internal/analytics"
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
	host := flag.String("host", config.Server.Host, "override server listen host")
	port := flag.Uint64("port", uint64(config.Server.Port), "override server listen port")

	flag.Parse()

	// If given a config file path, use that as default
	if *cfgPath != "" {
		err := config.Load(*cfgPath)
		if err != nil {
			log.Fatalln(err)
		}
	}

	// Override config file if explicit CLI args were passed
	config.Server.Host = *host
	if *port > math.MaxUint16 {
		log.Fatalf("%d is exceeds max vaild port number\n", *port)
	}
	config.Server.Port = uint16(*port)

	// Init the SQLite DB
	db, err := storage.Open(config.Server.DB)
	if err != nil || db == nil {
		log.Fatalf("failed to open database: %v\n", err)
	} else {
		log.Printf("Opened database %s\n", config.Server.DB)
		storage.DB = db
	}

	// Sync configured devices into the DB so alerts/events have a device_id.
	// Devices removed from config are kept so their history isn't lost.
	for _, devcfg := range config.Devices {
		if _, err := storage.UpsertDevice(storage.DB, devcfg.Name, devcfg.Host, devcfg.Type); err != nil {
			log.Fatalf("failed to sync device %s: %v\n", devcfg.Name, err)
		}
	}

	// Setup proxy to Prometheus database
	prometheusURL, err := url.Parse(fmt.Sprintf("http://%s:%d", config.Telemetry.Host, config.Telemetry.Port))
	if err != nil {
		log.Fatalf("Failed to parse PrometheusDB URL: %v\n", err)
	}
	proxy := httputil.NewSingleHostReverseProxy(prometheusURL)
	proxy.Rewrite = func(pr *httputil.ProxyRequest) {
		pr.SetXForwarded()
		pr.SetURL(prometheusURL)
		// maps host:port/api/metrics/v1/query -> prometheus:port/api/v1/query
		pr.Out.URL.Path = "/api" + strings.TrimPrefix(pr.Out.URL.Path, "/api/metrics")
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/me", auth.MeHandler)
	mux.HandleFunc("/api/login", auth.LoginHandler(config.Server.TLS))
	mux.HandleFunc("/api/logout", auth.LogoutHandler(config.Server.TLS))
	mux.HandleFunc("/api/refresh", auth.RefreshHandler(config.Server.TLS))

	mux.Handle("/api/metrics/", auth.AuthMiddleware(proxy.ServeHTTP)) // wraps existing Prometheus endpoints in our auth middleware
	mux.Handle("/api/devices", auth.AuthMiddleware(analytics.DevicesHandler(storage.DB)))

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
		fmt.Println("new device", dev.Name)
		go func(d *devices.Device) {
			if err := d.Watch(ctx, 15*time.Second); err != nil {
				// TODO: log error
			}
		}(dev)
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
	srvErr := make(chan error, 1)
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
	err = srv.Shutdown(ctx)
	return err
}
