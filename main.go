package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const usage = "usage: facts-ui -listen ADDR -inventory URL | facts-ui -version"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	listen := flag.String("listen", "", "listen on `ADDR`, such as 127.0.0.1:8081")
	inventoryURL := flag.String("inventory", "", "read from the facts-inventory at `URL`, such as http://127.0.0.1:8080")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if flag.NArg() > 0 {
		return fmt.Errorf("unexpected arguments %q; %s", flag.Args(), usage)
	}
	if *showVersion {
		printVersion()
		return nil
	}
	if *listen == "" {
		return fmt.Errorf("-listen is required; %s", usage)
	}
	if *inventoryURL == "" {
		return fmt.Errorf("-inventory is required; %s", usage)
	}
	u, err := url.Parse(*inventoryURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("-inventory %q is not an http or https URL", *inventoryURL)
	}
	inv := inventory{
		base:   strings.TrimSuffix(*inventoryURL, "/"),
		client: &http.Client{Timeout: 60 * time.Second},
	}
	return serve(&http.Server{Addr: *listen, Handler: newHandler(inv), ReadHeaderTimeout: 10 * time.Second})
}

// serve runs until SIGINT or SIGTERM, then lets the requests in flight
// finish.
func serve(server *http.Server) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() { errc <- server.ListenAndServe() }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
