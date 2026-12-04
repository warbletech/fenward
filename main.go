package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/warbletech/fenward/internal/config"
	"github.com/warbletech/fenward/internal/mcp"
	"github.com/warbletech/fenward/internal/metrics"
)

// version is overridden at release time by goreleaser via -ldflags "-X main.version=...".
var version = "0.1.0"

func main() {
	var (
		mode        = flag.String("mode", "readonly", "Server mode: readonly | readwrite")
		transport   = flag.String("transport", "stdio", "MCP transport: stdio | http")
		addr        = flag.String("addr", ":8811", "HTTP listen address (only used when transport=http)")
		kubeconfig  = flag.String("kubeconfig", "", "Path to kubeconfig file (defaults to in-cluster config)")
		namespace   = flag.String("namespace", "", "Restrict to a single namespace (empty = all namespaces)")
		metricsAddr = flag.String("metrics-addr", os.Getenv("FENWARD_METRICS_ADDR"), "Optional separate listen address for GET /metrics, e.g. 127.0.0.1:9090 (env FENWARD_METRICS_ADDR; empty = off). With transport=http, /metrics is also served on --addr")
		ver         = flag.Bool("version", false, "Print version and exit")
	)
	flag.Parse()

	if *ver {
		fmt.Printf("fenward %s (formerly heron-ops)\n", version)
		os.Exit(0)
	}

	log.Printf("[fenward] version=%s mode=%s transport=%s", version, *mode, *transport)

	cfg := config.New(*kubeconfig, *namespace, *mode)

	m, err := metrics.New(metrics.NewRegistry())
	if err != nil {
		log.Fatalf("[fenward] failed to initialise metrics: %v", err)
	}
	m.SetBuildInfo(version, string(cfg.Mode))

	srv, err := mcp.NewServer(cfg, mcp.WithMetrics(m))
	if err != nil {
		log.Fatalf("[fenward] failed to initialise server: %v", err)
	}

	if *metricsAddr != "" {
		// Logs go to stderr; stdout stays reserved for the stdio transport.
		log.Printf("[fenward] serving metrics on %s/metrics", *metricsAddr)
		go func() {
			if err := metrics.ListenAndServe(*metricsAddr, m); err != nil {
				log.Printf("[fenward] metrics listener error: %v", err)
			}
		}()
	}

	switch *transport {
	case "stdio":
		log.Println("[fenward] listening on stdio")
		if err := srv.ServeStdio(); err != nil {
			log.Fatalf("[fenward] stdio error: %v", err)
		}
	case "http":
		log.Printf("[fenward] listening on %s", *addr)
		if err := srv.ServeHTTP(*addr); err != nil {
			log.Fatalf("[fenward] http error: %v", err)
		}
	default:
		log.Fatalf("[fenward] unknown transport %q, use stdio or http", *transport)
	}
}
