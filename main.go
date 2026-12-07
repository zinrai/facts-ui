package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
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
	inv, err := newInventory(*inventoryURL)
	if err != nil {
		return fmt.Errorf("-inventory %w", err)
	}
	return serve(&http.Server{
		Addr: *listen, Handler: newHandler(inv), ReadHeaderTimeout: headerWait,
		// No time to write an answer in: a CSV of every host is as long
		// in the writing as its reader is slow. An idle connection is
		// closed, which a proxy in front may not do.
		IdleTimeout: 2 * time.Minute,
	})
}

// headerWait is how long a client may take to send the head of its
// request. One that connects and sends nothing would otherwise hold its
// connection for as long as it likes.
const headerWait = 10 * time.Second

// serve runs until SIGINT or SIGTERM, then gives the requests in flight
// 30 seconds to finish: a page that is being read gets its end, and a
// stop is not held up for as long as a slow reader takes.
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
