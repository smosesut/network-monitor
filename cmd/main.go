package main

import (
	"flag"
	"log"
	"net/http"
	"network-monitor/internal/config"
	"strconv"
)

func main() {
	// Default config
	config := config.NewConfig()

	// Command-line inputs
	cfgPath := flag.String("config", "", "path to config file")
	host := flag.String("host", config.Server.Host, "server listen ip")
	port := flag.Uint64("port", uint64(config.Server.Port), "server listen port")

	flag.Parse()

	// If given a config file path, use that as default
	if *cfgPath != "" {
		err := config.Load(*cfgPath)
		if err != nil {
			log.Fatalln(err)
		}
	}

	// Baby's first HTTP handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("Hi mom"))
	})

	addr := *host + ":" + strconv.FormatUint(uint64(*port), 10)
	log.Printf("Serving on http://%s\n", addr)
	log.Fatalln(http.ListenAndServe(addr, nil))
}
