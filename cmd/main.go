package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"network-monitor/internal/config"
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

	// Baby's first HTTP handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("Hi mom"))
	})

	addr := fmt.Sprintf("%s:%d", config.Server.Host, config.Server.Port)
	log.Printf("Serving on http://%s\n", addr)
	log.Fatalln(http.ListenAndServe(addr, nil))
}
